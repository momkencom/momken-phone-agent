package com.momken.phoneagent.agent

import android.content.Context
import android.content.Intent
import android.graphics.Bitmap
import android.graphics.PixelFormat
import android.hardware.display.DisplayManager
import android.hardware.display.VirtualDisplay
import android.media.ImageReader
import android.media.projection.MediaProjection
import android.media.projection.MediaProjectionManager
import android.os.Handler
import android.os.HandlerThread
import android.os.SystemClock
import android.util.Log
import okhttp3.WebSocket
import okio.ByteString
import java.io.ByteArrayOutputStream
import java.util.concurrent.atomic.AtomicBoolean

/** Native MediaProjection/ImageReader capture. No WebRTC/JNI initialization is involved. */
internal class NativeScreenCaptureEngine(
    context: Context,
    resultCode: Int,
    projectionGrant: Intent,
    private val profile: ScreenCaptureProfile,
    private val onScreenshot: (ByteArray) -> Unit,
    private val onProjectionStopped: () -> Unit
) {
    private val appContext = context.applicationContext
    private val stopped = AtomicBoolean(false)
    private val worker = HandlerThread("MomkenNativeScreenCapture").apply { start() }
    private val handler = Handler(worker.looper)
    private val projection: MediaProjection
    private val reader: ImageReader
    private val display: VirtualDisplay
    @Volatile private var socket: WebSocket? = null
    @Volatile private var lastFrameAtNanos = 0L

    init {
        val manager = appContext.getSystemService(Context.MEDIA_PROJECTION_SERVICE) as MediaProjectionManager
        projection = manager.getMediaProjection(resultCode, projectionGrant)
            ?: throw IllegalStateException("Android did not provide a MediaProjection")
        val metrics = appContext.resources.displayMetrics
        val (width, height) = profile.dimensions(metrics.widthPixels, metrics.heightPixels)
        reader = ImageReader.newInstance(width, height, PixelFormat.RGBA_8888, 2)
        projection.registerCallback(object : MediaProjection.Callback() {
            override fun onStop() {
                Log.i(TAG, "Android MediaProjection stopped")
                stop()
                onProjectionStopped()
            }
        }, handler)
        reader.setOnImageAvailableListener({ source -> captureLatest(source) }, handler)
        display = projection.createVirtualDisplay(
            "MomkenPhoneScreen", width, height, metrics.densityDpi,
            DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR, reader.surface, null, handler
        ) ?: throw IllegalStateException("Could not create Android virtual display")
        Log.i(TAG, "Native screen capture started ${width}x${height}; JPEG quality=${profile.jpegQuality}")
    }

    fun attachStream(webSocket: WebSocket) {
        if (!stopped.get()) socket = webSocket
    }

    fun detachStream(webSocket: WebSocket? = null) {
        if (webSocket == null || socket === webSocket) socket = null
    }

    private fun captureLatest(source: ImageReader) {
        if (stopped.get()) return
        val now = SystemClock.elapsedRealtimeNanos()
        // Respect the selected profile's frame rate and always acquire the newest image.
        if (!profile.shouldCapture(now, lastFrameAtNanos)) {
            source.acquireLatestImage()?.close()
            return
        }
        val image = try { source.acquireLatestImage() } catch (error: Exception) {
            Log.w(TAG, "Could not acquire screen image", error); null
        } ?: return
        lastFrameAtNanos = now
        val jpeg = try { encodeJpeg(image) } catch (error: Exception) {
            Log.w(TAG, "Could not encode native screen frame", error); null
        } finally { image.close() }
        if (jpeg != null) {
            onScreenshot(jpeg)
            val currentSocket = socket
            if (currentSocket != null) {
                if (jpeg.size > MAX_FRAME_BYTES) {
                    Log.w(TAG, "Skipping oversized JPEG frame: ${jpeg.size} bytes")
                } else if (currentSocket.queueSize() > MAX_QUEUED_BYTES) {
                    Log.d(TAG, "Dropping JPEG frame while the network queue is congested")
                } else if (!currentSocket.send(ByteString.of(*jpeg))) {
                    Log.w(TAG, "Screen frame queue rejected a JPEG frame")
                }
            }
        }
    }

    private fun encodeJpeg(image: android.media.Image): ByteArray? {
        val plane = image.planes.firstOrNull() ?: return null
        val pixelStride = plane.pixelStride
        val rowStride = plane.rowStride
        if (pixelStride != 4 || rowStride < image.width * pixelStride) return null

        // Image.Plane buffers may omit padding after the final row. Pack rows into
        // a tightly-strided buffer rather than copying rowStride * height bytes.
        val rowBytes = image.width * 4
        val rgba = ByteArray(rowBytes * image.height)
        val source = plane.buffer.duplicate()
        for (row in 0 until image.height) {
            val sourceOffset = row * rowStride
            if (source.limit() - sourceOffset < rowBytes) return null
            source.position(sourceOffset)
            source.get(rgba, row * rowBytes, rowBytes)
        }
        val bitmap = Bitmap.createBitmap(image.width, image.height, Bitmap.Config.ARGB_8888)
        try {
            bitmap.copyPixelsFromBuffer(java.nio.ByteBuffer.wrap(rgba))
            val output = ByteArrayOutputStream()
            if (!bitmap.compress(Bitmap.CompressFormat.JPEG, profile.jpegQuality, output)) return null
            return output.toByteArray()
        } finally { bitmap.recycle() }
    }

    fun stop() {
        if (!stopped.compareAndSet(false, true)) return
        socket = null
        runCatching { display.release() }
        runCatching { reader.setOnImageAvailableListener(null, null) }
        runCatching { reader.close() }
        runCatching { projection.stop() }
        worker.quitSafely()
    }

    companion object {
        private const val TAG = "MomkenNativeScreen"
        private const val MAX_FRAME_BYTES = 2 * 1024 * 1024
        private const val MAX_QUEUED_BYTES = 1L * 1024 * 1024
    }
}
