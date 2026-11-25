package com.momken.phoneagent.permissions

import android.service.notification.NotificationListenerService
import android.service.notification.StatusBarNotification
import java.util.concurrent.CopyOnWriteArrayList

 data class CapturedNotification(val packageName: String, val title: String, val text: String, val postedAt: Long)

class NotificationCaptureService : NotificationListenerService() {
    override fun onNotificationPosted(sbn: StatusBarNotification?) {
        sbn ?: return
        val extras = sbn.notification.extras
        val title = extras.getCharSequence("android.title")?.toString().orEmpty()
        val text = extras.getCharSequence("android.text")?.toString().orEmpty()
        if (title.isNotBlank() || text.isNotBlank()) {
            val safe = CapturedNotification(sbn.packageName, title.take(200), text.take(1000), sbn.postTime)
            recent.removeAll { it.packageName == safe.packageName && it.postedAt == safe.postedAt }
            recent.add(0, safe)
            while (recent.size > 100) recent.removeAt(recent.lastIndex)
            synchronized(notificationMonitor) { notificationMonitor.notifyAll() }
        }
    }
    companion object {
        private val recent = CopyOnWriteArrayList<CapturedNotification>()
        private val notificationMonitor = java.lang.Object()
        fun snapshot(): List<CapturedNotification> = recent.toList()
        fun waitForNewerThan(timestamp: Long, timeoutMs: Long): CapturedNotification? {
            val deadline = System.currentTimeMillis() + timeoutMs.coerceIn(500, 20000)
            synchronized(notificationMonitor) {
                while (true) {
                    recent.firstOrNull { it.postedAt > timestamp }?.let { return it }
                    val remaining = deadline - System.currentTimeMillis()
                    if (remaining <= 0) return null
                    notificationMonitor.wait(remaining)
                }
            }
        }
    }
}
