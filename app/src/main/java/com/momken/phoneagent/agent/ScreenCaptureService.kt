package com.momken.phoneagent.agent

import android.app.Notification
import com.momken.phoneagent.ScreenIceServer
import com.momken.phoneagent.CrashDiagnostics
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
        CrashDiagnostics.record(this, "ScreenCaptureService onStartCommand; intent=${intent != null}; engineActive=${engine != null}; sdk=${Build.VERSION.SDK_INT}; release=${Build.VERSION.RELEASE}; manufacturer=${Build.MANUFACTURER}; model=${Build.MODEL}; abi=${Build.SUPPORTED_ABIS.firstOrNull()}")
        if (engine != null) {
            publishStatus(true, null)
            return START_STICKY
        }
        try {
            // Promote immediately: Android requires a foreground service to publish its
            // notification before doing projection/WebRTC initialization work.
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

            val code = intent?.getIntExtra(EXTRA_RESULT_CODE, 0) ?: 0
            val data = if (Build.VERSION.SDK_INT >= 33) intent?.getParcelableExtra(EXTRA_DATA, Intent::class.java)
                else @Suppress("DEPRECATION") intent?.getParcelableExtra(EXTRA_DATA)
            if (data == null || code == 0) {
                publishStatus(false, "لم تصل نتيجة موافقة مشاركة الشاشة من Android")
                stopSelf(startId)
                return START_NOT_STICKY
            }

            val profile = ScreenCaptureProfile.from(getSharedPreferences("agent", MODE_PRIVATE).getString("screen_quality_mode", "auto"))
            val buffer = ScreenshotFrameBuffer(3_000)
            CrashDiagnostics.record(this, "ScreenCaptureService: constructing WebRtcScreenEngine")
            val capture = WebRtcScreenEngine(this, data, profile, buffer::publish) {
                publishStatus(false, "تم إيقاف مشاركة الشاشة من النظام")
                stopSelf()
            }
            CrashDiagnostics.record(this, "ScreenCaptureService: WebRtcScreenEngine constructor returned")
            frameBuffer = buffer
            engine = capture
            activeEngine = capture
            publishStatus(true, null)
            android.util.Log.i("MomkenScreen", "Screen capture service started successfully")
            CrashDiagnostics.record(this, "Screen capture engine initialized successfully")
        } catch (error: Throwable) {
            android.util.Log.e("MomkenScreen", "MediaProjection/WebRTC startup failed", error)
            CrashDiagnostics.record(this, "MediaProjection/WebRTC startup failed: ${error.stackTraceToString()}")
            frameBuffer = null
            activeEngine = null
            engine?.let { runCatching { it.stop() } }
            engine = null
            publishStatus(false, "تعذر بدء مشاركة الشاشة: ${error.javaClass.simpleName}: ${error.message ?: "unknown error"}")
            stopSelf(startId)
        }
        return START_NOT_STICKY
    }

    private fun publishStatus(started: Boolean, error: String?) {
        sendBroadcast(Intent(ACTION_STATUS).setPackage(packageName)
            .putExtra(EXTRA_STARTED, started)
            .putExtra(EXTRA_ERROR, error))
    }

    override fun onDestroy() {
        android.util.Log.i("MomkenScreen", "MediaProjection screen session stopped")
        CrashDiagnostics.record(this, "ScreenCaptureService onDestroy")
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
        const val ACTION_STATUS = "com.momken.phoneagent.SCREEN_CAPTURE_STATUS"
        const val EXTRA_STARTED = "started"
        const val EXTRA_ERROR = "error"
        private const val CHANNEL = "momken_phone_screen"
        @Volatile private var frameBuffer: ScreenshotFrameBuffer? = null
        @Volatile private var activeEngine: WebRtcScreenEngine? = null

        fun hasSession(): Boolean = frameBuffer != null
        fun latestScreenshot(): ByteArray? = frameBuffer?.await()
        fun attachSignaling(socket: okhttp3.WebSocket, turnServers: List<ScreenIceServer>) { activeEngine?.attachSignaling(socket, turnServers) }
        fun handleSignal(message: String) { activeEngine?.handleSignal(message) }
        fun closePeer() { activeEngine?.closePeer() }
    }
}
