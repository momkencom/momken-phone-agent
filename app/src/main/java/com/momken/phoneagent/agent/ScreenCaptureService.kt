package com.momken.phoneagent.agent

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.Intent
import android.content.pm.ServiceInfo
import android.media.projection.MediaProjectionManager
import android.os.Build
import android.os.IBinder

/** Owns the single Android MediaProjection grant and exposes its WebRTC video track to a session. */
class ScreenCaptureService : Service() {
    @Volatile private var engine: WebRtcScreenEngine? = null

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        if (engine != null) return START_STICKY
        val code = intent?.getIntExtra(EXTRA_RESULT_CODE, 0) ?: 0
        val data = if (Build.VERSION.SDK_INT >= 33) intent?.getParcelableExtra(EXTRA_DATA, Intent::class.java)
            else @Suppress("DEPRECATION") intent?.getParcelableExtra(EXTRA_DATA)
        if (data == null || code == 0) { stopSelf(); return START_NOT_STICKY }
        val manager = getSystemService(NotificationManager::class.java)
        if (Build.VERSION.SDK_INT >= 26) manager.createNotificationChannel(
            NotificationChannel(CHANNEL, "Screen capture", NotificationManager.IMPORTANCE_LOW)
        )
        val builder = if (Build.VERSION.SDK_INT >= 26) Notification.Builder(this, CHANNEL) else Notification.Builder(this)
        val notification = builder.setContentTitle("Momken Phone Agent")
            .setContentText("مشاركة الشاشة مفعّلة بإذن Android")
            .setSmallIcon(android.R.drawable.ic_menu_camera).build()
        if (Build.VERSION.SDK_INT >= 29) startForeground(52, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_MEDIA_PROJECTION)
        else startForeground(52, notification)
        try {
            val profile = ScreenCaptureProfile.from(getSharedPreferences("agent", MODE_PRIVATE).getString("screen_quality_mode", "auto"))
            val buffer = ScreenshotFrameBuffer(3_000)
            val capture = WebRtcScreenEngine(this, data, profile, buffer::publish) { stopSelf() }
            frameBuffer = buffer
            engine = capture
            activeEngine = capture
        } catch (error: Exception) {
            android.util.Log.e("MomkenScreen", "MediaProjection/WebRTC startup failed", error)
            frameBuffer = null
            activeEngine = null
            stopSelf()
        }
        return START_NOT_STICKY
    }

    override fun onDestroy() {
        android.util.Log.i("MomkenScreen", "MediaProjection screen session stopped")
        engine?.stop()
        engine = null
        activeEngine = null
        frameBuffer = null
        super.onDestroy()
    }

    override fun onBind(intent: Intent?): IBinder? = null

    companion object {
        const val EXTRA_RESULT_CODE = "result_code"
        const val EXTRA_DATA = "result_data"
        private const val CHANNEL = "momken_phone_screen"
        @Volatile private var frameBuffer: ScreenshotFrameBuffer? = null
        @Volatile private var activeEngine: WebRtcScreenEngine? = null

        fun hasSession(): Boolean = frameBuffer != null
        fun latestScreenshot(): ByteArray? = frameBuffer?.await()
        fun attachSignaling(socket: okhttp3.WebSocket) { activeEngine?.attachSignaling(socket) }
        fun handleSignal(message: String) { activeEngine?.handleSignal(message) }
        fun closePeer() { activeEngine?.closePeer() }
    }
}
