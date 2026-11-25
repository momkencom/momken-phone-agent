package com.momken.phoneagent.agent

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.Intent
import android.content.pm.ServiceInfo
import android.graphics.Bitmap
import android.graphics.PixelFormat
import android.hardware.display.DisplayManager
import android.hardware.display.VirtualDisplay
import android.media.ImageReader
import android.media.projection.MediaProjection
import android.media.projection.MediaProjectionManager
import android.os.Build
import android.os.IBinder
import android.os.SystemClock
import android.util.DisplayMetrics
import android.view.WindowManager
import java.io.ByteArrayOutputStream

class ScreenCaptureService : Service() {
    private var projection: MediaProjection? = null
    private var display: VirtualDisplay? = null
    private var reader: ImageReader? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val code = intent?.getIntExtra(EXTRA_RESULT_CODE, 0) ?: 0
        val data = if (Build.VERSION.SDK_INT >= 33) intent?.getParcelableExtra(EXTRA_DATA, Intent::class.java) else @Suppress("DEPRECATION") intent?.getParcelableExtra(EXTRA_DATA)
        if (data == null || code == 0) { stopSelf(); return START_NOT_STICKY }
        val manager = getSystemService(NotificationManager::class.java)
        if (Build.VERSION.SDK_INT >= 26) manager.createNotificationChannel(NotificationChannel(CHANNEL, "Screen capture", NotificationManager.IMPORTANCE_LOW))
        val builder = if (Build.VERSION.SDK_INT >= 26) Notification.Builder(this, CHANNEL) else Notification.Builder(this)
        val notification = builder.setContentTitle("Momken Phone Agent") .setContentText("مشاركة الشاشة مفعّلة بإذن Android") .setSmallIcon(android.R.drawable.ic_menu_camera).build()
        if (Build.VERSION.SDK_INT >= 29) startForeground(52, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PROJECTION) else startForeground(52, notification)
        try {
        val pm = getSystemService(MediaProjectionManager::class.java)
        projection = pm.getMediaProjection(code, data)
        val metrics = DisplayMetrics()
        @Suppress("DEPRECATION")
        (getSystemService(WINDOW_SERVICE) as WindowManager).defaultDisplay.getRealMetrics(metrics)
        val profile = ScreenCaptureProfile.from(getSharedPreferences("agent", MODE_PRIVATE).getString("screen_quality_mode", "auto"))
        val sourceWidth = metrics.widthPixels; val sourceHeight = metrics.heightPixels; val density = metrics.densityDpi
        val (w, h) = profile.dimensions(sourceWidth, sourceHeight)
        reader = ImageReader.newInstance(w, h, PixelFormat.RGBA_8888, 3)
        val newFrameBuffer = ScreenshotFrameBuffer(3_000)
        var lastFrameNanos = 0L
        reader?.setOnImageAvailableListener({ imageReader ->
            val image = imageReader.acquireLatestImage() ?: return@setOnImageAvailableListener
            try {
                val now = SystemClock.elapsedRealtimeNanos()
                if (!profile.shouldCapture(now, lastFrameNanos)) return@setOnImageAvailableListener
                lastFrameNanos = now
                val frameWidth = image.width; val frameHeight = image.height
                val plane = image.planes[0]; val buffer = plane.buffer
                val pixelStride = plane.pixelStride; val rowStride = plane.rowStride
                val rowPadding = rowStride - pixelStride * frameWidth
                val bitmap = Bitmap.createBitmap(frameWidth + rowPadding / pixelStride, frameHeight, Bitmap.Config.ARGB_8888)
                bitmap.copyPixelsFromBuffer(buffer)
                val cropped = Bitmap.createBitmap(bitmap, 0, 0, frameWidth, frameHeight)
                val out = ByteArrayOutputStream(); cropped.compress(Bitmap.CompressFormat.JPEG, profile.jpegQuality, out)
                newFrameBuffer.publish(out.toByteArray()); bitmap.recycle(); cropped.recycle()
            } finally { image.close() }
        }, null)
        projection?.registerCallback(object : MediaProjection.Callback() { override fun onStop() { stopSelf() } }, null)
        display = projection?.createVirtualDisplay("MomkenPhoneAgent", w, h, density, DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR, reader?.surface, null, null)
        if (display == null) { stopSelf(); return START_NOT_STICKY }
        frameBuffer = newFrameBuffer
        android.util.Log.i("MomkenScreen", "MediaProjection capture session started: ${w}x${h}, mode=${profile.mode}, maxFps=${profile.maxFps}")
        } catch (error: Exception) {
            android.util.Log.e("MomkenScreen", "MediaProjection startup failed", error)
            frameBuffer = null
            stopSelf()
        }
        return START_NOT_STICKY
    }
    override fun onDestroy() { android.util.Log.i("MomkenScreen", "MediaProjection capture session stopped"); display?.release(); display = null; reader?.close(); reader = null; projection?.stop(); projection = null; frameBuffer = null; super.onDestroy() }
    override fun onBind(intent: Intent?): IBinder? = null
    companion object {
        const val EXTRA_RESULT_CODE = "result_code"; const val EXTRA_DATA = "result_data"
        private const val CHANNEL = "momken_phone_screen"
        @Volatile private var frameBuffer: ScreenshotFrameBuffer? = null
        fun hasSession(): Boolean = frameBuffer != null
        fun latestScreenshot(): ByteArray? = frameBuffer?.await()
    }
}
