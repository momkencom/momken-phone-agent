package com.momken.phoneagent.agent

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.app.Service
import android.content.Intent
import android.net.Uri
import android.content.pm.ApplicationInfo
import android.provider.Settings
import androidx.core.content.FileProvider
import androidx.core.app.NotificationManagerCompat
import java.io.File
import android.os.Build
import android.os.IBinder
import com.momken.phoneagent.AgentEndpoint
import com.momken.phoneagent.DeviceCredentialStore
import com.momken.phoneagent.DeviceScreenStreamClient
import com.momken.phoneagent.permissions.NotificationCaptureService
import com.momken.phoneagent.permissions.PhoneAccessibilityService
import androidx.documentfile.provider.DocumentFile
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import okhttp3.Response
import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit
import org.json.JSONObject
import java.security.MessageDigest
import android.util.Base64
import android.util.Log

class AgentForegroundService : Service() {
    @Volatile private var running = false
    @Volatile private var screenStreamThread: Thread? = null
    @Volatile private var screenSignalSocket: WebSocket? = null
    private val screenStreamClient = DeviceScreenStreamClient()
    private val client = OkHttpClient.Builder().connectTimeout(10, TimeUnit.SECONDS).readTimeout(25, TimeUnit.SECONDS).build()
    override fun onCreate() {
        super.onCreate()
        val manager = getSystemService(NotificationManager::class.java)
        if (Build.VERSION.SDK_INT >= 26) manager.createNotificationChannel(NotificationChannel(CHANNEL, "Phone Agent connection", NotificationManager.IMPORTANCE_LOW))
        val builder = if (Build.VERSION.SDK_INT >= 26) Notification.Builder(this, CHANNEL) else Notification.Builder(this)
        startForeground(41, builder.setContentTitle("Momken Phone Agent").setContentText("خدمة الوكيل تعمل").setSmallIcon(android.R.drawable.stat_notify_sync).build())
    }
    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val prefs = getSharedPreferences("agent", MODE_PRIVATE)
        if (!prefs.getBoolean("enabled", false) || !DeviceCredentialStore.hasCredential(this)) {
            stopSelf(startId)
            return START_NOT_STICKY
        }
        if (!running) {
            running = true
            Thread({ pollLoop() }, "momken-agent-poll").start()
            screenStreamThread = Thread({ screenStreamLoop() }, "momken-screen-signal").also { it.start() }
        }
        return START_STICKY
    }
    /** Waits for an owner-approved MediaProjection session before consuming a device ticket. */
    private fun screenStreamLoop() {
        while (running) {
            try {
                val prefs = getSharedPreferences("agent", MODE_PRIVATE)
                if (!prefs.getBoolean("enabled", false)) break
                if (!ScreenCaptureService.hasSession()) {
                    Thread.sleep(2000)
                    continue
                }
                val base = prefs.getString("endpoint", "").orEmpty().trimEnd('/')
                val token = DeviceCredentialStore.read(this).orEmpty()
                if (!AgentEndpoint.isAllowed(base) || token.length < 32) {
                    Thread.sleep(3000)
                    continue
                }
                val ticket = screenStreamClient.fetchPendingTicket(base, token)
                if (ticket == null) {
                    Thread.sleep(2500)
                    continue
                }
                prefs.edit().putString("screen_stream_state", "ticket_received").putString("screen_stream_error", "").apply()
                val closed = CountDownLatch(1)
                val socket = screenStreamClient.connect(base, ticket, object : WebSocketListener() {
                    override fun onOpen(webSocket: WebSocket, response: Response) {
                        prefs.edit().putString("screen_stream_state", "signaling_connected").apply()
                        ScreenCaptureService.attachSignaling(webSocket, ticket.iceServers)
                        Log.i(TAG, "Screen WebRTC signaling channel connected")
                    }
                    override fun onMessage(webSocket: WebSocket, text: String) {
                        val type = runCatching { JSONObject(text).optString("type") }.getOrDefault("")
                        if (type == "offer" || type == "ice-candidate") ScreenCaptureService.handleSignal(text)
                    }
                    override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                        webSocket.close(code, reason)
                        closed.countDown()
                    }
                    override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                        ScreenCaptureService.closePeer()
                        prefs.edit().putString("screen_stream_state", "disconnected").apply()
                        closed.countDown()
                    }
                    override fun onFailure(webSocket: WebSocket, error: Throwable, response: Response?) {
                        ScreenCaptureService.closePeer()
                        prefs.edit().putString("screen_stream_state", "error")
                            .putString("screen_stream_error", (error.message ?: "signaling failed").take(160)).apply()
                        Log.w(TAG, "Screen signaling connection failed", error)
                        closed.countDown()
                    }
                })
                screenSignalSocket = socket
                while (running && ScreenCaptureService.hasSession() && !closed.await(1, TimeUnit.SECONDS)) { /* keep the signaling session alive */ }
                socket.close(1000, if (running) "screen capture stopped" else "agent stopping")
                screenSignalSocket = null
                if (running) Thread.sleep(1500)
            } catch (error: Exception) {
                getSharedPreferences("agent", MODE_PRIVATE).edit()
                    .putString("screen_stream_state", "error")
                    .putString("screen_stream_error", (error.message ?: "screen signaling error").take(160)).apply()
                Log.w(TAG, "Screen signaling poll failed", error)
                try { Thread.sleep(3000) } catch (_: InterruptedException) { break }
            }
        }
    }

    private fun pollLoop() {
        while (running) {
            try {
                val prefs = getSharedPreferences("agent", MODE_PRIVATE)
                val base = prefs.getString("endpoint", "").orEmpty().trimEnd('/')
                val token = DeviceCredentialStore.read(this).orEmpty()
                if (!prefs.getBoolean("enabled", false)) { running = false; stopSelf(); break }
                if (!AgentEndpoint.isAllowed(base) || token.length < 32) { Thread.sleep(3000); continue }
                val request = Request.Builder().url("$base/agent/next").header("Authorization", "Bearer $token").get().build()
                client.newCall(request).execute().use { response ->
                    if (response.code == 204) {
                        prefs.edit().putLong("last_contact_at", System.currentTimeMillis()).putString("last_contact_error", "").apply()
                        return@use
                    }
                    if (!response.isSuccessful) {
                        val error = "HTTP ${response.code}"
                        prefs.edit().putString("last_contact_error", error).apply()
                        Log.w(TAG, "Agent poll rejected: $error")
                        Thread.sleep(1500)
                        return@use
                    }
                    prefs.edit().putLong("last_contact_at", System.currentTimeMillis()).putString("last_contact_error", "").apply()
                    val task = JSONObject(response.body?.string().orEmpty())
                    val id = task.optString("id")
                    val name = task.optString("name")
                    val args = task.optJSONObject("arguments") ?: JSONObject()
                    val result = runCatching {
                        val mode = prefs.getString("control_mode", ControlModePolicy.READ_ONLY) ?: ControlModePolicy.READ_ONLY
                        if (!prefs.getBoolean("enabled", false)) throw SecurityException("الجهاز متوقف")
                        if (!ControlModePolicy.isAllowed(mode, name)) throw SecurityException("الأمر غير مسموح في وضع ${if (mode == ControlModePolicy.READ_ONLY) "القراءة فقط" else "الإيقاف"}")
                        execute(name, args)
                    }
                    val payload = JSONObject().put("id", id)
                    if (result.isSuccess) payload.put("result", result.getOrNull()) else payload.put("error", result.exceptionOrNull()?.message ?: "command failed")
                    val post = Request.Builder().url("$base/agent/result").header("Authorization", "Bearer $token").post(payload.toString().toRequestBody(JSON)).build()
                    client.newCall(post).execute().close()
                }
            } catch (error: Exception) {
                getSharedPreferences("agent", MODE_PRIVATE).edit().putString("last_contact_error", error.javaClass.simpleName + ": " + (error.message ?: "connection error").take(160)).apply()
                Log.w(TAG, "Agent poll failed; retrying", error)
                try { Thread.sleep(2500) } catch (_: InterruptedException) { break }
            }
        }
    }
    private fun execute(name: String, args: JSONObject): Any {
        return when (name) {
            "open_url" -> {
                val url = args.optString("url")
                require(url.startsWith("https://") || url.startsWith("http://")) { "Only HTTP(S) URLs are allowed" }
                startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(url)).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK))
                "Opened URL in the default browser"
            }
            "read_page" -> PhoneAccessibilityService.instance?.visibleText() ?: throw IllegalStateException("فعّل صلاحية الوصول للشاشة أولاً")
            "get_screen_state" -> PhoneAccessibilityService.instance?.screenState() ?: throw IllegalStateException("فعّل صلاحية الوصول للشاشة أولاً")
            "wait_for_element" -> {
                val service = PhoneAccessibilityService.instance ?: throw IllegalStateException("فعّل صلاحية الوصول للشاشة أولاً")
                service.waitForElement(args.optString("selector"), args.optString("value"), args.optLong("timeoutMs", 10000))
            }
            "wait_for_screen_change" -> waitForScreenChange(args.optLong("timeoutMs", 10000))
            "swipe" -> {
                val service = PhoneAccessibilityService.instance ?: throw IllegalStateException("فعّل صلاحية الوصول أولاً")
                if (!service.swipe(args.optInt("x1"), args.optInt("y1"), args.optInt("x2"), args.optInt("y2"), args.optLong("durationMs", 450))) throw IllegalStateException("تعذر تنفيذ الإيماءة") else "Swipe dispatched"
            }
            "long_press" -> {
                val service = PhoneAccessibilityService.instance ?: throw IllegalStateException("فعّل صلاحية الوصول أولاً")
                if (!service.longPress(args.optInt("x"), args.optInt("y"), args.optLong("durationMs", 800))) throw IllegalStateException("تعذر تنفيذ الضغط المطوّل") else "Long press dispatched"
            }
            "click_element" -> {
                val service = PhoneAccessibilityService.instance ?: throw IllegalStateException("فعّل صلاحية الوصول أولاً")
                if (!service.clickElement(args.optString("selector"), args.optString("value"))) throw IllegalStateException("لم يتم العثور على عنصر قابل للنقر") else "Element clicked"
            }
            "focus_element" -> {
                val service = PhoneAccessibilityService.instance ?: throw IllegalStateException("فعّل صلاحية الوصول أولاً")
                if (!service.focusElement(args.optString("selector"), args.optString("value"))) throw IllegalStateException("لم يتم العثور على العنصر") else "Element focused"
            }
            "set_element_text" -> {
                val service = PhoneAccessibilityService.instance ?: throw IllegalStateException("فعّل صلاحية الوصول أولاً")
                if (!service.setElementText(args.optString("selector"), args.optString("value"), args.optString("text"))) throw IllegalStateException("تعذر تحديث نص العنصر") else "Element text updated"
            }
            "scroll" -> {
                val service = PhoneAccessibilityService.instance ?: throw IllegalStateException("فعّل صلاحية الوصول أولاً")
                if (!service.scroll(args.optString("direction"))) throw IllegalStateException("لم يتم العثور على عنصر قابل للتمرير") else "Scroll performed"
            }
            "press_back", "press_home" -> {
                val service = PhoneAccessibilityService.instance ?: throw IllegalStateException("فعّل صلاحية الوصول أولاً")
                val action = if (name == "press_back") "back" else "home"
                if (!service.performGlobal(action)) throw IllegalStateException("تعذر تنفيذ إجراء النظام") else "تم تنفيذ ${if (action == "back") "رجوع" else "الرئيسية"}"
            }
            "take_screenshot" -> Base64.encodeToString(ScreenCaptureService.latestScreenshot() ?: throw IllegalStateException(if (ScreenCaptureService.hasSession()) "تم تفعيل المشاركة لكن لم يصل إطار شاشة بعد؛ أبقِ الهاتف مستيقظاً وأعد المحاولة" else "جلسة مشاركة الشاشة غير نشطة؛ ابدأ المشاركة من التطبيق ووافق على نافذة Android"), Base64.NO_WRAP)
            "list_files" -> {
                val rootUri = getSharedPreferences("agent", MODE_PRIVATE).getString("folder_uri", null) ?: throw IllegalStateException("اختر مجلداً من التطبيق أولاً")
                val root = DocumentFile.fromTreeUri(this, Uri.parse(rootUri)) ?: throw IllegalStateException("المجلد غير متاح")
                org.json.JSONArray().also { array -> root.listFiles().take(500).forEach { f -> array.put(JSONObject().put("name", f.name).put("directory", f.isDirectory).put("size", f.length())) } }.toString()
            }
            "read_file" -> {
                val name = args.optString("name").take(255)
                require(name.isNotBlank() && !name.contains("/") && !name.contains("\\")) { "اسم ملف غير صالح" }
                val rootUri = getSharedPreferences("agent", MODE_PRIVATE).getString("folder_uri", null) ?: throw IllegalStateException("اختر مجلداً من التطبيق أولاً")
                val root = DocumentFile.fromTreeUri(this, Uri.parse(rootUri)) ?: throw IllegalStateException("المجلد غير متاح")
                val file = root.findFile(name) ?: throw IllegalArgumentException("الملف غير موجود")
                require(file.isFile && file.length() <= 2_000_000) { "الملف غير صالح أو أكبر من 2 MB" }
                contentResolver.openInputStream(file.uri)?.use { input -> input.readBytes().toString(Charsets.UTF_8).take(100_000) } ?: throw IllegalStateException("تعذر فتح الملف")
            }
            "create_file" -> {
                val name = safeFileName(args.optString("name"))
                val root = selectedFolder()
                require(root.findFile(name) == null) { "الملف موجود مسبقاً" }
                val created = root.createFile(args.optString("mimeType", "text/plain"), name) ?: throw IllegalStateException("تعذر إنشاء الملف")
                JSONObject().put("name", created.name).put("uri", created.uri.toString()).toString()
            }
            "write_file" -> {
                val name = safeFileName(args.optString("name"))
                val content = args.optString("content")
                require(content.toByteArray(Charsets.UTF_8).size <= 1_000_000) { "محتوى الملف يتجاوز 1 MB" }
                val file = selectedFolder().findFile(name) ?: throw IllegalArgumentException("الملف غير موجود")
                require(file.isFile) { "المسار ليس ملفاً" }
                contentResolver.openOutputStream(file.uri, "wt")?.use { it.write(content.toByteArray(Charsets.UTF_8)) } ?: throw IllegalStateException("تعذر فتح الملف للكتابة")
                "Wrote ${content.length} characters to $name"
            }
            "delete_file" -> {
                val name = safeFileName(args.optString("name"))
                val file = selectedFolder().findFile(name) ?: throw IllegalArgumentException("الملف غير موجود")
                require(file.isFile) { "حذف المجلدات غير مدعوم؛ احذف الملفات داخله أولاً" }
                if (!file.delete()) throw IllegalStateException("تعذر حذف الملف") else "Deleted $name"
            }
            "rename_file" -> {
                val name = safeFileName(args.optString("name")); val newName = safeFileName(args.optString("newName"))
                val root = selectedFolder(); val file = root.findFile(name) ?: throw IllegalArgumentException("الملف غير موجود")
                require(root.findFile(newName) == null) { "الاسم الجديد مستخدم" }
                if (!file.renameTo(newName)) throw IllegalStateException("تعذرت إعادة تسمية الملف") else "Renamed $name to $newName"
            }
            "create_directory" -> {
                val name = safeFileName(args.optString("name")); val root = selectedFolder()
                require(root.findFile(name) == null) { "المجلد موجود مسبقاً" }
                val dir = root.createDirectory(name) ?: throw IllegalStateException("تعذر إنشاء المجلد")
                JSONObject().put("name", dir.name).put("directory", dir.isDirectory).toString()
            }
            "get_notifications" -> {
                val rows = NotificationCaptureService.snapshot()
                org.json.JSONArray().also { array -> rows.forEach { n -> array.put(JSONObject().put("package", n.packageName).put("title", n.title).put("text", n.text).put("postedAt", n.postedAt)) } }.toString()
            }
            "wait_for_notification" -> {
                val since = args.optLong("since", 0).takeIf { it > 0 } ?: System.currentTimeMillis()
                val n = NotificationCaptureService.waitForNewerThan(since, args.optLong("timeoutMs", 15000))
                    ?: throw IllegalStateException("لم يصل إشعار جديد خلال المهلة")
                JSONObject().put("package", n.packageName).put("title", n.title).put("text", n.text).put("postedAt", n.postedAt).toString()
            }
            "browse_storage" -> PhoneDataTools.browseStorage(this, args.optString("path"))
            "upload_file" -> PhoneDataTools.uploadFile(this, args.optString("name"), args.optString("contentBase64"), args.optBoolean("overwrite", false))
            "download_file" -> PhoneDataTools.downloadFile(this, args.optString("name"))
            "move_file" -> PhoneDataTools.moveFile(this, args.optString("name"), args.optString("destinationPath"))
            "list_media" -> PhoneDataTools.listMedia(this, args.optString("mediaType"), args.optString("query"), args.optInt("limit", 50))
            "open_media", "play_music" -> PhoneDataTools.openMedia(this, if (name == "play_music") "music" else args.optString("mediaType"), args.optLong("id"))
            "create_music_playlist" -> PhoneDataTools.createMusicPlaylist(this, args.optString("name"), args.optJSONArray("trackIds")?.let { a -> (0 until a.length()).map { a.optLong(it) } } ?: emptyList())
            "search_sms" -> PhoneDataTools.searchSms(this, args.optString("query"), args.optInt("limit", 50))
            "send_sms" -> PhoneDataTools.sendSms(this, args.optString("phoneNumber"), args.optString("message"))
            "list_call_logs" -> PhoneDataTools.listCallLogs(this, args.optString("query"), args.optInt("limit", 50))
            "search_contacts" -> PhoneDataTools.searchContacts(this, args.optString("query"), args.optInt("limit", 50))
            "get_contact" -> PhoneDataTools.getContact(this, args.optLong("contactId"))
            "save_contact" -> PhoneDataTools.saveContact(this, args.optString("displayName"), args.optString("phoneNumber"), args.optString("email"))
            "edit_contact" -> PhoneDataTools.editContact(this, args.optLong("contactId"))
            "delete_contact" -> PhoneDataTools.deleteContact(this, args.optLong("contactId"))
            "export_app_apk" -> PhoneDataTools.exportAppApk(this, args.optString("packageName"))
            "list_apps" -> listInstalledApps()
            "open_app" -> openInstalledApp(args.optString("packageName"))
            "install_app" -> requestInstallApp(args.optString("apkUrl"))
            "uninstall_app" -> requestUninstallApp(args.optString("packageName"))
            "get_app_info" -> getInstalledAppInfo(args.optString("packageName"))
            "get_device_info" -> {
                val packageInfo = if (Build.VERSION.SDK_INT >= 33) packageManager.getPackageInfo(packageName, android.content.pm.PackageManager.PackageInfoFlags.of(0)) else @Suppress("DEPRECATION") packageManager.getPackageInfo(packageName, 0)
                JSONObject()
                    .put("manufacturer", Build.MANUFACTURER)
                    .put("model", Build.MODEL)
                    .put("androidVersion", Build.VERSION.RELEASE)
                    .put("apiLevel", Build.VERSION.SDK_INT)
                    .put("appVersion", packageInfo.versionName ?: "unknown")
                    .toString()
            }
            "tap" -> {
                val service = PhoneAccessibilityService.instance ?: throw IllegalStateException("فعّل صلاحية الوصول أولاً")
                val ok = service.tap(args.optInt("x"), args.optInt("y"))
                if (!ok) throw IllegalStateException("تعذر تنفيذ اللمس") else "Tap dispatched"
            }
            "type_text" -> {
                val service = PhoneAccessibilityService.instance ?: throw IllegalStateException("فعّل صلاحية الوصول أولاً")
                if (!service.typeText(args.optString("text"))) throw IllegalStateException("لا يوجد حقل نصي نشط") else "Text entered"
            }
            else -> throw IllegalArgumentException("Unsupported command: $name")
        }
    }
    private fun waitForScreenChange(timeoutMs: Long): String {
        val initial = ScreenCaptureService.latestScreenshot()
            ?: throw IllegalStateException("فعّل مشاركة الشاشة ووافق على نافذة Android أولاً")
        val initialHash = MessageDigest.getInstance("SHA-256").digest(initial)
        val deadline = System.currentTimeMillis() + timeoutMs.coerceIn(500, 20000)
        while (System.currentTimeMillis() < deadline) {
            Thread.sleep(250)
            val current = ScreenCaptureService.latestScreenshot() ?: continue
            val currentHash = MessageDigest.getInstance("SHA-256").digest(current)
            if (!MessageDigest.isEqual(initialHash, currentHash)) {
                return Base64.encodeToString(current, Base64.NO_WRAP)
            }
        }
        throw IllegalStateException("لم يتغير محتوى الشاشة خلال المهلة المحددة")
    }

    private fun getInstalledAppInfo(targetPackage: String): String {
        require(targetPackage.matches(Regex("^[A-Za-z0-9_]+(\\.[A-Za-z0-9_]+)+$"))) { "اسم حزمة التطبيق غير صالح" }
        val app = if (Build.VERSION.SDK_INT >= 33) packageManager.getApplicationInfo(targetPackage, android.content.pm.PackageManager.ApplicationInfoFlags.of(0))
            else @Suppress("DEPRECATION") packageManager.getApplicationInfo(targetPackage, 0)
        val info = if (Build.VERSION.SDK_INT >= 33) packageManager.getPackageInfo(targetPackage, android.content.pm.PackageManager.PackageInfoFlags.of(0))
            else @Suppress("DEPRECATION") packageManager.getPackageInfo(targetPackage, 0)
        val versionCode = if (Build.VERSION.SDK_INT >= 28) info.longVersionCode else @Suppress("DEPRECATION") info.versionCode.toLong()
        return JSONObject()
            .put("packageName", targetPackage)
            .put("label", app.loadLabel(packageManager).toString().take(160))
            .put("versionName", info.versionName ?: "")
            .put("versionCode", versionCode)
            .put("enabled", app.enabled)
            .put("systemApp", (app.flags and ApplicationInfo.FLAG_SYSTEM) != 0)
            .put("firstInstallTime", info.firstInstallTime)
            .put("lastUpdateTime", info.lastUpdateTime)
            .put("launchable", packageManager.getLaunchIntentForPackage(targetPackage) != null)
            .toString()
    }

    private fun selectedFolder(): DocumentFile {
        val rootUri = getSharedPreferences("agent", MODE_PRIVATE).getString("folder_uri", null) ?: throw IllegalStateException("اختر مجلداً من التطبيق أولاً")
        return DocumentFile.fromTreeUri(this, Uri.parse(rootUri)) ?: throw IllegalStateException("المجلد غير متاح")
    }

    private fun safeFileName(value: String): String {
        val name = value.trim().take(255)
        require(name.isNotBlank() && name != "." && name != ".." && !name.contains("/") && !name.contains("\\")) { "اسم ملف غير صالح" }
        return name
    }

    private fun listInstalledApps(): String {
        val apps = packageManager.getInstalledApplications(0)
            .map { info ->
                val launchable = packageManager.getLaunchIntentForPackage(info.packageName) != null
                JSONObject()
                    .put("name", info.loadLabel(packageManager).toString().take(120))
                    .put("packageName", info.packageName)
                    .put("systemApp", (info.flags and ApplicationInfo.FLAG_SYSTEM) != 0)
                    .put("launchable", launchable)
            }
            .sortedBy { it.optString("name").lowercase() }
            .take(500)
        return JSONObject().put("count", apps.size).put("apps", org.json.JSONArray(apps)).toString()
    }

    private fun openInstalledApp(packageName: String): String {
        require(packageName.matches(Regex("^[A-Za-z0-9_]+(\\.[A-Za-z0-9_]+)+$"))) { "اسم حزمة التطبيق غير صالح" }
        val launch = packageManager.getLaunchIntentForPackage(packageName)
            ?: throw IllegalArgumentException("التطبيق غير مثبت أو لا يملك شاشة تشغيل")
        launch.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
        startActivity(launch)
        return "تم طلب فتح التطبيق: $packageName"
    }

    private fun requestInstallApp(apkUrl: String): String {
        val uri = Uri.parse(apkUrl)
        require(uri.scheme == "https" && uri.host == "dev.phone.momken.com" && uri.userInfo == null && uri.path.orEmpty().startsWith("/apks/")) {
            "يسمح بتثبيت APK من نطاق الاختبار dev.phone.momken.com فقط"
        }
        if (Build.VERSION.SDK_INT >= 26 && !packageManager.canRequestPackageInstalls()) {
            val settings = Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES, Uri.parse("package:$packageName"))
            postAppAction("السماح بتثبيت التطبيقات", "اضغط هنا لمنح Momken Phone Agent صلاحية تثبيت APK، ثم أعد المحاولة", settings, 7101)
            return "افتح إشعار Momken للسماح بالتثبيت، ثم أعد تنفيذ الأمر"
        }
        val request = Request.Builder().url(apkUrl).get().build()
        val directory = File(cacheDir, "apk-install").apply { mkdirs() }
        val apk = File(directory, "momken-agent-install.apk")
        client.newCall(request).execute().use { response ->
            if (!response.isSuccessful) throw IllegalStateException("تعذر تنزيل APK: HTTP ${response.code}")
            require(response.request.url.isHttps && response.request.url.host == "dev.phone.momken.com") { "رابط APK أعاد توجيهاً إلى نطاق غير مسموح" }
            val body = response.body ?: throw IllegalStateException("ملف APK فارغ")
            require(body.contentLength() == -1L || body.contentLength() in 1..(100L * 1024 * 1024)) { "حجم APK غير صالح أو يتجاوز 100 MB" }
            body.byteStream().use { input -> apk.outputStream().use { output ->
                val buffer = ByteArray(8192); var total = 0L
                while (true) { val read = input.read(buffer); if (read < 0) break; total += read; require(total <= 100L * 1024 * 1024) { "حجم APK يتجاوز 100 MB" }; output.write(buffer, 0, read) }
                require(total > 0) { "ملف APK فارغ" }
            } }
        }
        val contentUri = FileProvider.getUriForFile(this, "$packageName.fileprovider", apk)
        val install = Intent(Intent.ACTION_VIEW).setDataAndType(contentUri, "application/vnd.android.package-archive")
            .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION)
        postAppAction("تطبيق جاهز للتثبيت", "اضغط هنا لفتح مثبت Android وإكمال تثبيت التطبيق", install, 7102)
        return "تم تنزيل APK؛ اضغط إشعار Momken لفتح مثبت Android وتأكيد التثبيت"
    }

    private fun requestUninstallApp(packageName: String): String {
        require(packageName.matches(Regex("^[A-Za-z0-9_]+(\\.[A-Za-z0-9_]+)+$"))) { "اسم حزمة التطبيق غير صالح" }
        require(packageName != this.packageName) { "لا يمكن للتطبيق إزالة نفسه" }
        val info = try {
            if (Build.VERSION.SDK_INT >= 33) packageManager.getApplicationInfo(packageName, android.content.pm.PackageManager.ApplicationInfoFlags.of(0))
            else @Suppress("DEPRECATION") packageManager.getApplicationInfo(packageName, 0)
        } catch (_: Exception) { throw IllegalArgumentException("التطبيق غير مثبت") }
        require((info.flags and ApplicationInfo.FLAG_SYSTEM) == 0) { "إزالة تطبيقات النظام محظورة لحماية الهاتف" }
        val uninstall = Intent(Intent.ACTION_DELETE, Uri.parse("package:$packageName"))
        postAppAction("تأكيد إزالة التطبيق", "اضغط هنا لفتح شاشة Android وإزالة $packageName", uninstall, packageName.hashCode())
        return "تم تجهيز إزالة التطبيق؛ اضغط إشعار Momken ثم أكد الإزالة في Android"
    }

    private fun postAppAction(title: String, message: String, action: Intent, notificationId: Int) {
        if (!NotificationManagerCompat.from(this).areNotificationsEnabled()) {
            throw SecurityException("فعّل إشعارات Momken Phone Agent حتى نعرض إجراء التأكيد الخاص بنظام Android")
        }
        val manager = getSystemService(NotificationManager::class.java)
        if (Build.VERSION.SDK_INT >= 26) {
            manager.createNotificationChannel(NotificationChannel(APP_ACTION_CHANNEL, "إجراءات التطبيقات", NotificationManager.IMPORTANCE_HIGH))
        }
        val pending = PendingIntent.getActivity(this, notificationId, action.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK), PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE)
        val builder = if (Build.VERSION.SDK_INT >= 26) Notification.Builder(this, APP_ACTION_CHANNEL) else Notification.Builder(this)
        manager.notify(notificationId, builder.setContentTitle(title).setContentText(message)
            .setSmallIcon(android.R.drawable.stat_sys_warning).setContentIntent(pending).setAutoCancel(true).build())
    }

    override fun onDestroy() {
        running = false
        screenSignalSocket?.close(1000, "agent stopped")
        screenSignalSocket = null
        screenStreamClient.close()
        super.onDestroy()
    }
    override fun onBind(intent: Intent?): IBinder? = null
    companion object { private const val TAG = "MomkenPhoneAgent"; private const val CHANNEL = "momken_phone_agent"; private const val APP_ACTION_CHANNEL = "momken_phone_agent_app_actions"; private val JSON = "application/json; charset=utf-8".toMediaType() }
}
