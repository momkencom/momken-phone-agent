package com.momken.phoneagent.agent

import android.content.Context
import android.content.Intent
import com.momken.phoneagent.ScreenIceServer
import com.momken.phoneagent.CrashDiagnostics
import android.graphics.Rect
import android.graphics.ImageFormat
import android.media.projection.MediaProjection
import android.os.SystemClock
import android.util.Log
import android.graphics.YuvImage
import okhttp3.WebSocket
import org.json.JSONObject
import org.webrtc.*
import java.io.ByteArrayOutputStream
import java.nio.ByteBuffer
import java.util.concurrent.atomic.AtomicBoolean
import java.util.Collections

/** Uses the owner's single MediaProjection grant for both WebRTC video and MCP screenshot frames. */
internal class WebRtcScreenEngine(
    context: Context,
    projectionGrant: Intent,
    private val profile: ScreenCaptureProfile,
    private val onScreenshot: (ByteArray) -> Unit,
    private val onProjectionStopped: () -> Unit
) {
    private val appContext = context.applicationContext
    // WebRTC native code must be initialized before creating EGL or texture resources.
    private val egl: EglBase
    private val textureHelper: SurfaceTextureHelper
    private val factory: PeerConnectionFactory
    private val source: VideoSource
    private val track: VideoTrack
    private val capturer: ScreenCapturerAndroid
    private val stopped = AtomicBoolean(false)
    @Volatile private var peer: PeerConnection? = null
    @Volatile private var socket: WebSocket? = null
    private val pendingRemoteCandidates = Collections.synchronizedList(mutableListOf<IceCandidate>())
    @Volatile private var lastJpegAt = 0L

    init {
        CrashDiagnostics.record(appContext, "WebRTC init: native factory initialization begin")
        synchronized(INIT_LOCK) {
            if (!initialized) {
                PeerConnectionFactory.initialize(
                    PeerConnectionFactory.InitializationOptions.builder(appContext).createInitializationOptions()
                )
                initialized = true
            }
        }
        CrashDiagnostics.record(appContext, "WebRTC init: native factory initialization complete")

        CrashDiagnostics.record(appContext, "WebRTC init: EGL creation begin")
        egl = EglBase.create()
        CrashDiagnostics.record(appContext, "WebRTC init: EGL creation complete")

        CrashDiagnostics.record(appContext, "WebRTC init: texture helper creation begin")
        textureHelper = SurfaceTextureHelper.create("MomkenScreenCapture", egl.eglBaseContext)
            ?: throw IllegalStateException("Could not create WebRTC SurfaceTextureHelper")
        CrashDiagnostics.record(appContext, "WebRTC init: texture helper creation complete")

        CrashDiagnostics.record(appContext, "WebRTC init: PeerConnectionFactory creation begin")
        factory = PeerConnectionFactory.builder()
            .setVideoEncoderFactory(DefaultVideoEncoderFactory(egl.eglBaseContext, true, true))
            .setVideoDecoderFactory(DefaultVideoDecoderFactory(egl.eglBaseContext))
            .createPeerConnectionFactory()
        CrashDiagnostics.record(appContext, "WebRTC init: PeerConnectionFactory creation complete")

        CrashDiagnostics.record(appContext, "WebRTC init: video source creation begin")
        source = factory.createVideoSource(true)
        CrashDiagnostics.record(appContext, "WebRTC init: video source creation complete")
        track = factory.createVideoTrack("momken-screen-track", source).apply { setEnabled(true) }
        CrashDiagnostics.record(appContext, "WebRTC init: ScreenCapturerAndroid creation begin")
        capturer = ScreenCapturerAndroid(projectionGrant, object : MediaProjection.Callback() {
            override fun onStop() {
                Log.i(TAG, "Android MediaProjection stopped")
                onProjectionStopped()
            }
        })
        CrashDiagnostics.record(appContext, "WebRTC init: ScreenCapturerAndroid initialize begin")
        capturer.initialize(textureHelper, appContext, source.capturerObserver)
        CrashDiagnostics.record(appContext, "WebRTC init: ScreenCapturerAndroid initialize complete")
        track.addSink { frame -> captureJpeg(frame) }
        val metrics = appContext.resources.displayMetrics
        val (width, height) = profile.dimensions(metrics.widthPixels, metrics.heightPixels)
        CrashDiagnostics.record(appContext, "WebRTC init: startCapture begin ${width}x${height}@${profile.maxFps}")
        capturer.startCapture(width, height, profile.maxFps)
        CrashDiagnostics.record(appContext, "WebRTC init: startCapture complete")
        Log.i(TAG, "WebRTC screen capturer started ${width}x${height} at ${profile.maxFps}fps")
    }

    fun attachSignaling(webSocket: WebSocket, turnServers: List<ScreenIceServer>) {
        if (stopped.get()) return
        closePeer()
        socket = webSocket
        val iceServers = buildList {
            add(PeerConnection.IceServer.builder("stun:stun.l.google.com:19302").createIceServer())
            turnServers.forEach { server ->
                server.urls.forEach { url ->
                    add(PeerConnection.IceServer.builder(url)
                        .setUsername(server.username)
                        .setPassword(server.credential)
                        .createIceServer())
                }
            }
        }
        val configuration = PeerConnection.RTCConfiguration(iceServers).apply { sdpSemantics = PeerConnection.SdpSemantics.UNIFIED_PLAN }
        val observer = object : PeerConnection.Observer {
            override fun onSignalingChange(state: PeerConnection.SignalingState) { Log.d(TAG, "Signaling: $state") }
            override fun onIceConnectionChange(state: PeerConnection.IceConnectionState) { Log.i(TAG, "ICE: $state") }
            override fun onIceConnectionReceivingChange(receiving: Boolean) {}
            override fun onIceGatheringChange(state: PeerConnection.IceGatheringState) { Log.d(TAG, "ICE gathering: $state") }
            override fun onIceCandidate(candidate: IceCandidate) {
                sendSignal("ice-candidate", JSONObject()
                    .put("candidate", candidate.sdp)
                    .put("sdpMid", candidate.sdpMid)
                    .put("sdpMLineIndex", candidate.sdpMLineIndex))
            }
            override fun onIceCandidatesRemoved(candidates: Array<out IceCandidate>) {}
            override fun onAddStream(stream: MediaStream) {}
            override fun onRemoveStream(stream: MediaStream) {}
            override fun onDataChannel(channel: DataChannel) {}
            override fun onRenegotiationNeeded() {}
            override fun onConnectionChange(newState: PeerConnection.PeerConnectionState) { Log.i(TAG, "Peer connection: $newState") }
        }
        peer = factory.createPeerConnection(configuration, observer)?.also { connection ->
            connection.addTrack(track, listOf("momken-screen"))
        }
        if (peer == null) Log.e(TAG, "Could not create WebRTC peer connection")
    }

    fun handleSignal(raw: String) {
        val connection = peer ?: return
        try {
            val message = JSONObject(raw)
            when (message.optString("type")) {
                "offer" -> {
                    val data = message.getJSONObject("data")
                    val offer = SessionDescription(SessionDescription.Type.OFFER, data.getString("sdp"))
                    connection.setRemoteDescription(object : SdpObserver {
                        override fun onSetSuccess() {
                            synchronized(pendingRemoteCandidates) {
                                pendingRemoteCandidates.forEach { connection.addIceCandidate(it) }
                                pendingRemoteCandidates.clear()
                            }
                            connection.createAnswer(object : SdpObserver {
                                override fun onCreateSuccess(answer: SessionDescription) {
                                    connection.setLocalDescription(object : SdpObserver {
                                        override fun onSetSuccess() {
                                            sendSignal("answer", JSONObject().put("type", "answer").put("sdp", answer.description))
                                        }
                                        override fun onSetFailure(error: String) { Log.e(TAG, "Set local SDP failed: $error") }
                                        override fun onCreateSuccess(description: SessionDescription) {}
                                        override fun onCreateFailure(error: String) {}
                                    }, answer)
                                }
                                override fun onCreateFailure(error: String) { Log.e(TAG, "Create answer failed: $error") }
                                override fun onSetSuccess() {}
                                override fun onSetFailure(error: String) {}
                            }, MediaConstraints())
                        }
                        override fun onSetFailure(error: String) { Log.e(TAG, "Set remote SDP failed: $error") }
                        override fun onCreateSuccess(description: SessionDescription) {}
                        override fun onCreateFailure(error: String) {}
                    }, offer)
                }
                "ice-candidate" -> {
                    val data = message.getJSONObject("data")
                    val candidate = IceCandidate(
                        data.optString("sdpMid"), data.optInt("sdpMLineIndex"), data.getString("candidate")
                    )
                    if (connection.remoteDescription == null) pendingRemoteCandidates.add(candidate)
                    else connection.addIceCandidate(candidate)
                }
            }
        } catch (error: Exception) {
            Log.e(TAG, "Invalid WebRTC signaling payload", error)
        }
    }

    fun closePeer() {
        peer?.let { runCatching { it.close(); it.dispose() } }
        peer = null
        socket = null
        pendingRemoteCandidates.clear()
    }

    fun stop() {
        if (!stopped.compareAndSet(false, true)) return
        closePeer()
        runCatching { capturer.stopCapture() }
        capturer.dispose()
        track.dispose()
        source.dispose()
        textureHelper.dispose()
        factory.dispose()
        egl.release()
    }

    private fun sendSignal(type: String, data: JSONObject) {
        val payload = JSONObject().put("type", type).put("data", data).toString()
        if (socket?.send(payload) != true) Log.w(TAG, "Could not send WebRTC $type signal")
    }

    private fun captureJpeg(frame: VideoFrame) {
        val now = SystemClock.elapsedRealtime()
        if (now - lastJpegAt < 1000) return
        lastJpegAt = now
        val i420 = frame.buffer.toI420() ?: return
        try {
            val width = i420.width
            val height = i420.height
            val nv21 = ByteArray(width * height * 3 / 2)
            val y = i420.dataY.duplicate(); val u = i420.dataU.duplicate(); val v = i420.dataV.duplicate()
            for (row in 0 until height) for (column in 0 until width) {
                nv21[row * width + column] = y.get(row * i420.strideY + column)
            }
            val chromaOffset = width * height
            for (row in 0 until height / 2) for (column in 0 until width / 2) {
                val index = chromaOffset + row * width + column * 2
                nv21[index] = v.get(row * i420.strideV + column)
                nv21[index + 1] = u.get(row * i420.strideU + column)
            }
            val output = ByteArrayOutputStream()
            if (YuvImage(nv21, ImageFormat.NV21, width, height, null)
                    .compressToJpeg(Rect(0, 0, width, height), profile.jpegQuality, output)) {
                onScreenshot(output.toByteArray())
            }
        } catch (error: Exception) {
            Log.w(TAG, "Could not encode a screenshot frame", error)
        } finally {
            i420.release()
        }
    }

    companion object {
        private const val TAG = "MomkenWebRTC"
        private val INIT_LOCK = Any()
        @Volatile private var initialized = false
    }
}
