package com.momken.phoneagent.agent

import android.app.Notification
import android.app.ActivityManager
import android.os.StatFs
import android.os.PowerManager
import android.os.BatteryManager
import android.os.Process
import android.os.Debug
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.app.Service
import android.content.Intent
import android.content.IntentFilter
import android.net.Uri
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import java.nio.file.Files
import android.content.pm.ApplicationInfo
import android.provider.Settings
import androidx.core.content.FileProvider
import androidx.core.app.NotificationManagerCompat
import java.io.File
import android.os.Build
import android.os.IBinder
import com.momken.phoneagent.AgentDiagnosticsSnapshot
import com.momken.phoneagent.DeviceMetricsSnapshot
import com.momken.phoneagent.AgentProcessSnapshot
import com.momken.phoneagent.AppStorageSnapshot
import com.momken.phoneagent.NetworkStatusSnapshot
import com.momken.phoneagent.AgentConnectionSnapshot
import com.momken.phoneagent.AppPermissionSnapshot
import com.momken.phoneagent.AppComponentSnapshot
import com.momken.phoneagent.AppLaunchSnapshot
import com.momken.phoneagent.AppBuildSnapshot
import com.momken.phoneagent.CrashDiagnostics
import com.momken.phoneagent.AgentEndpoint
import com.momken.phoneagent.BuildConfig
import com.momken.phoneagent.DeviceCredentialStore
import com.momken.phoneagent.DeviceScreenStreamClient
import com.momken.phoneagent.permissions.PhoneAccessibilityService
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
                        ScreenCaptureService.attachStream(webSocket)
                        Log.i(TAG, "Native screen frame channel connected")
                    }
                    override fun onMessage(webSocket: WebSocket, text: String) {
                        // Text messages are session notifications; JPEG frames arrive as binary messages.
                    }
                    override fun onClosing(webSocket: WebSocket, code: Int, reason: String) {
                        webSocket.close(code, reason)
                        closed.countDown()
                    }
                    override fun onClosed(webSocket: WebSocket, code: Int, reason: String) {
                        ScreenCaptureService.detachStream(webSocket)
                        prefs.edit().putString("screen_stream_state", "disconnected").apply()
                        closed.countDown()
                    }
                    override fun onFailure(webSocket: WebSocket, error: Throwable, response: Response?) {
                        ScreenCaptureService.detachStream(webSocket)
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
                    updateAgentActivity(name, active = true)
                    val result = try {
                        runCatching {
                            val mode = prefs.getString("control_mode", ControlModePolicy.READ_ONLY) ?: ControlModePolicy.READ_ONLY
                            if (!prefs.getBoolean("enabled", false)) throw SecurityException("الجهاز متوقف")
                            if (!ControlModePolicy.isAllowed(mode, name)) throw SecurityException("الأمر غير مسموح في وضع ${if (mode == ControlModePolicy.READ_ONLY) "القراءة فقط" else "الإيقاف"}")
                            execute(name, args)
                        }
                    } finally {
                        updateAgentActivity(name, active = false)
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
    private fun updateAgentActivity(toolName: String, active: Boolean) {
        if (active) PhoneAccessibilityService.instance?.showAgentActivity(toolName)
        else PhoneAccessibilityService.instance?.clearAgentActivity()
        val manager = getSystemService(NotificationManager::class.java)
        val builder = if (Build.VERSION.SDK_INT >= 26) Notification.Builder(this, CHANNEL) else Notification.Builder(this)
        val notification = builder
            .setContentTitle(if (active) "Momken Phone Agent · AI Agent active" else "Momken Phone Agent")
            .setContentText(if (active) "AI Agent is using this device · " + toolName.replace('_', ' ') else "خدمة الوكيل تعمل")
            .setSmallIcon(android.R.drawable.stat_notify_sync)
            .setOngoing(true)
            .build()
        manager.notify(41, notification)
    }

    private fun execute(name: String, args: JSONObject): Any {
        return when (name) {
            "open_chrome" -> {
                val rawUrl = args.optString("url").trim()
                val uri = Uri.parse(rawUrl)
                require((uri.scheme == "https" || uri.scheme == "http") && !uri.host.isNullOrBlank() && uri.userInfo == null) { "Only valid HTTP(S) URLs are allowed" }
                val intent = Intent(Intent.ACTION_VIEW, uri).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                intent.setPackage("com.android.chrome")
                require(packageManager.resolveActivity(intent, 0) != null) { "Google Chrome is not installed on this phone" }
                startActivity(intent)
                "Opened ${uri.host} in Google Chrome"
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
            "list_apps" -> listInstalledApps()
            "open_app" -> openInstalledApp(args.optString("packageName"))
            "install_app" -> requestInstallApp(args.optString("apkUrl"))
            "get_app_info" -> getInstalledAppInfo(args.optString("packageName"))
            "get_app_build_info" -> getInstalledAppBuildInfo(args.optString("packageName"))
            "get_app_permissions" -> getInstalledAppPermissions(args.optString("packageName"))
            "get_app_components" -> getInstalledAppComponents(args.optString("packageName"))
            "get_app_launch_info" -> getInstalledAppLaunchInfo(args.optString("packageName"))
            "get_device_display_info" -> getDeviceDisplayInfo()
            "get_app_state" -> {
                val screen = PhoneAccessibilityService.instance?.screenState()?.let(::JSONObject)
                val power = getSystemService(POWER_SERVICE) as PowerManager
                JSONObject()
                    .put("capturedAtMillis", System.currentTimeMillis())
                    .put("foregroundPackage", screen?.optString("packageName").orEmpty().ifBlank { JSONObject.NULL })
                    .put("activeWindowAvailable", screen?.optBoolean("available") ?: false)
                    .put("screenInteractive", power.isInteractive)
                    .put("window", screen?.optJSONObject("window") ?: JSONObject.NULL)
                    .put("accessibilityConnected", PhoneAccessibilityService.instance != null)
                    .toString()
            }
            "assert_app_state" -> {
                val screen = PhoneAccessibilityService.instance?.screenState()?.let(::JSONObject)
                val power = getSystemService(POWER_SERVICE) as PowerManager
                val actualPackage = screen?.optString("packageName")?.takeIf { it.isNotBlank() && it != "null" }
                val accessibilityConnected = PhoneAccessibilityService.instance != null
                val expectedInteractive = if (args.has("expectedScreenInteractive") && !args.isNull("expectedScreenInteractive")) args.getBoolean("expectedScreenInteractive") else null
                val expectedAccessibility = if (args.has("expectedAccessibilityConnected") && !args.isNull("expectedAccessibilityConnected")) args.getBoolean("expectedAccessibilityConnected") else null
                val result = AppStateAssertion.evaluate(
                    actualPackage = actualPackage,
                    actualInteractive = power.isInteractive,
                    actualAccessibilityConnected = accessibilityConnected,
                    expectedPackage = args.optString("expectedPackage"),
                    expectedInteractive = expectedInteractive,
                    expectedAccessibilityConnected = expectedAccessibility,
                )
                if (!result.passed) {
                    throw IllegalStateException("App state assertion failed: expected foreground package ${result.expectedPackage}, actual ${result.actualPackage ?: "unavailable"}; screenInteractive=${result.screenInteractive}; accessibilityConnected=${result.accessibilityConnected}")
                }
                JSONObject()
                    .put("passed", true)
                    .put("expectedPackage", result.expectedPackage)
                    .put("actualPackage", result.actualPackage ?: JSONObject.NULL)
                    .put("screenInteractive", result.screenInteractive)
                    .put("accessibilityConnected", result.accessibilityConnected)
                    .toString()
            }
            "get_device_metrics" -> {
                val activityManager = getSystemService(ACTIVITY_SERVICE) as ActivityManager
                val memory = ActivityManager.MemoryInfo().also(activityManager::getMemoryInfo)
                val processMemory = Debug.MemoryInfo().also { Debug.getMemoryInfo(it) }
                val stat = StatFs(filesDir.absolutePath)
                val battery = registerReceiver(null, IntentFilter(Intent.ACTION_BATTERY_CHANGED))
                val level = battery?.getIntExtra(BatteryManager.EXTRA_LEVEL, -1) ?: -1
                val scale = battery?.getIntExtra(BatteryManager.EXTRA_SCALE, -1) ?: -1
                val batteryPercent = if (level >= 0 && scale > 0) (level * 100 / scale) else -1
                val status = battery?.getIntExtra(BatteryManager.EXTRA_STATUS, -1) ?: -1
                val charging = status == BatteryManager.BATTERY_STATUS_CHARGING || status == BatteryManager.BATTERY_STATUS_FULL
                val snapshot = DeviceMetricsSnapshot.create(
                    memory.totalMem, memory.availMem, processMemory.totalPss.toLong() * 1024L,
                    stat.totalBytes, stat.availableBytes, batteryPercent,
                    battery?.getIntExtra(BatteryManager.EXTRA_TEMPERATURE, -1) ?: -1, charging
                )
                JSONObject()
                    .put("capturedAtMillis", System.currentTimeMillis())
                    .put("memoryTotalBytes", memory.totalMem)
                    .put("memoryAvailableBytes", memory.availMem)
                    .put("memoryUsedPercent", snapshot.memoryUsedPercent ?: JSONObject.NULL)
                    .put("appPssBytes", snapshot.appPssBytes)
                    .put("storageTotalBytes", stat.totalBytes)
                    .put("storageAvailableBytes", stat.availableBytes)
                    .put("storageUsedPercent", snapshot.storageUsedPercent ?: JSONObject.NULL)
                    .put("batteryPercent", snapshot.batteryPercent ?: JSONObject.NULL)
                    .put("batteryTemperatureC", snapshot.batteryTemperatureC ?: JSONObject.NULL)
                    .put("isCharging", snapshot.isCharging)
                    .toString()
            }
            "get_agent_process_info" -> {
                val runtime = Runtime.getRuntime()
                val processMemory = Debug.MemoryInfo().also { Debug.getMemoryInfo(it) }
                val nativeHeapSize = Debug.getNativeHeapSize()
                val snapshot = AgentProcessSnapshot.create(
                    processId = Process.myPid(),
                    processUid = Process.myUid(),
                    processCpuTimeMillis = Process.getElapsedCpuTime(),
                    pssBytes = processMemory.totalPss.toLong() * 1024L,
                    javaHeapAllocatedBytes = runtime.totalMemory() - runtime.freeMemory(),
                    javaHeapFreeBytes = runtime.freeMemory(),
                    javaHeapMaxBytes = runtime.maxMemory(),
                    nativeHeapAllocatedBytes = Debug.getNativeHeapAllocatedSize(),
                    nativeHeapSizeBytes = nativeHeapSize,
                    nativeHeapFreeBytes = Debug.getNativeHeapFreeSize(),
                    threadCount = Thread.activeCount(),
                )
                JSONObject()
                    .put("capturedAtMillis", System.currentTimeMillis())
                    .put("processId", snapshot.processId)
                    .put("processUid", snapshot.processUid)
                    .put("processCpuTimeMillis", snapshot.processCpuTimeMillis)
                    .put("pssBytes", snapshot.pssBytes)
                    .put("javaHeapAllocatedBytes", snapshot.javaHeapAllocatedBytes)
                    .put("javaHeapFreeBytes", snapshot.javaHeapFreeBytes)
                    .put("javaHeapMaxBytes", snapshot.javaHeapMaxBytes)
                    .put("nativeHeapAllocatedBytes", snapshot.nativeHeapAllocatedBytes)
                    .put("nativeHeapSizeBytes", snapshot.nativeHeapSizeBytes)
                    .put("nativeHeapFreeBytes", snapshot.nativeHeapFreeBytes)
                    .put("threadCount", snapshot.threadCount)
                    .put("scope", "current_agent_process_only")
                    .toString()
            }
            "get_app_storage_info" -> {
                val internalFiles = measureAppDirectory(filesDir)
                val cache = measureAppDirectory(cacheDir)
                val codeCache = measureAppDirectory(codeCacheDir)
                val externalFiles = measureAppDirectory(getExternalFilesDir(null))
                val externalCache = measureAppDirectory(externalCacheDir)
                val truncated = buildList {
                    if (internalFiles.truncated) add("internalFiles")
                    if (cache.truncated) add("cache")
                    if (codeCache.truncated) add("codeCache")
                    if (externalFiles.truncated) add("externalFiles")
                    if (externalCache.truncated) add("externalCache")
                }
                val snapshot = AppStorageSnapshot.create(
                    internalFiles.bytes, internalFiles.files,
                    cache.bytes, cache.files,
                    codeCache.bytes, codeCache.files,
                    externalFiles.bytes, externalFiles.files,
                    externalCache.bytes, externalCache.files,
                    truncated,
                )
                JSONObject()
                    .put("capturedAtMillis", System.currentTimeMillis())
                    .put("scope", "momken_phone_agent_app_directories_only")
                    .put("internalFilesBytes", snapshot.internalFilesBytes)
                    .put("internalFilesCount", snapshot.internalFilesCount)
                    .put("cacheBytes", snapshot.cacheBytes)
                    .put("cacheCount", snapshot.cacheCount)
                    .put("codeCacheBytes", snapshot.codeCacheBytes)
                    .put("codeCacheCount", snapshot.codeCacheCount)
                    .put("externalFilesBytes", snapshot.externalFilesBytes)
                    .put("externalFilesCount", snapshot.externalFilesCount)
                    .put("externalCacheBytes", snapshot.externalCacheBytes)
                    .put("externalCacheCount", snapshot.externalCacheCount)
                    .put("totalBytes", snapshot.totalBytes)
                    .put("totalFiles", snapshot.totalFiles)
                    .put("truncatedDirectories", org.json.JSONArray(snapshot.truncatedDirectories))
                    .toString()
            }
            "get_network_status" -> {
                val connectivity = getSystemService(CONNECTIVITY_SERVICE) as ConnectivityManager
                val network = connectivity.activeNetwork
                val capabilities = network?.let(connectivity::getNetworkCapabilities)
                val hasNetwork = network != null && capabilities != null
                val hasInternet = capabilities?.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET) == true
                val validated = capabilities?.hasCapability(NetworkCapabilities.NET_CAPABILITY_VALIDATED) == true
                val transports = buildList {
                    if (capabilities?.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) == true) add("wifi")
                    if (capabilities?.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR) == true) add("cellular")
                    if (capabilities?.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET) == true) add("ethernet")
                    if (capabilities?.hasTransport(NetworkCapabilities.TRANSPORT_VPN) == true) add("vpn")
                    if (capabilities?.hasTransport(NetworkCapabilities.TRANSPORT_BLUETOOTH) == true) add("bluetooth")
                }
                val snapshot = NetworkStatusSnapshot.create(hasNetwork, hasInternet, validated, if (hasNetwork) connectivity.isActiveNetworkMetered else false, transports)
                JSONObject()
                    .put("capturedAtMillis", System.currentTimeMillis())
                    .put("hasActiveNetwork", snapshot.hasActiveNetwork)
                    .put("hasInternetCapability", snapshot.hasInternetCapability)
                    .put("isValidated", snapshot.isValidated)
                    .put("isMetered", snapshot.isMetered)
                    .put("transports", org.json.JSONArray(snapshot.transports))
                    .toString()
            }
            "get_agent_connection_status" -> {
                val prefs = getSharedPreferences("agent", MODE_PRIVATE)
                val lastContactAt = prefs.getLong("last_contact_at", 0L)
                val snapshot = AgentConnectionSnapshot.create(
                    enabled = prefs.getBoolean("enabled", false),
                    hasCredential = DeviceCredentialStore.hasCredential(this),
                    endpoint = prefs.getString("endpoint", "").orEmpty(),
                    lastContactAtMillis = lastContactAt,
                    lastContactError = prefs.getString("last_contact_error", "").orEmpty(),
                    screenStreamState = prefs.getString("screen_stream_state", "").orEmpty(),
                    screenStreamError = prefs.getString("screen_stream_error", "").orEmpty(),
                    screenCaptureActive = ScreenCaptureService.hasSession(),
                )
                JSONObject()
                    .put("capturedAtMillis", System.currentTimeMillis())
                    .put("enabled", snapshot.enabled)
                    .put("hasCredential", snapshot.hasCredential)
                    .put("endpointConfigured", snapshot.endpointHost != null && AgentEndpoint.isAllowed(prefs.getString("endpoint", "").orEmpty()))
                    .put("endpointHost", snapshot.endpointHost ?: JSONObject.NULL)
                    .put("lastContactAtMillis", snapshot.lastContactAtMillis)
                    .put("lastContactAgeMillis", if (snapshot.lastContactAtMillis > 0) (System.currentTimeMillis() - snapshot.lastContactAtMillis).coerceAtLeast(0) else JSONObject.NULL)
                    .put("lastContactErrorCode", snapshot.lastContactErrorCode ?: JSONObject.NULL)
                    .put("serviceLoopRunning", running)
                    .put("screenSignalThreadRunning", screenStreamThread?.isAlive == true)
                    .put("screenStreamState", snapshot.screenStreamState)
                    .put("screenStreamErrorCode", snapshot.screenStreamErrorCode ?: JSONObject.NULL)
                    .put("screenCaptureActive", snapshot.screenCaptureActive)
                    .put("scope", "connection_metadata_only_no_credentials_or_endpoint_path")
                    .toString()
            }
            "get_agent_diagnostics" -> {
                val snapshot = AgentDiagnosticsSnapshot.create(
                    CrashDiagnostics.readLastCrash(this),
                    CrashDiagnostics.readEvents(this),
                    System.currentTimeMillis()
                )
                JSONObject()
                    .put("capturedAtMillis", snapshot.capturedAtMillis)
                    .put("hasCrashReport", snapshot.hasCrashReport)
                    .put("crashReport", snapshot.crashReport)
                    .put("recentEvents", snapshot.recentEvents)
                    .put("source", "momken_phone_agent")
                    .toString()
            }
            "get_device_info" -> {
                val packageInfo = if (Build.VERSION.SDK_INT >= 33) packageManager.getPackageInfo(packageName, android.content.pm.PackageManager.PackageInfoFlags.of(0)) else @Suppress("DEPRECATION") packageManager.getPackageInfo(packageName, 0)
                JSONObject()
                    .put("manufacturer", Build.MANUFACTURER)
                    .put("model", Build.MODEL)
                    .put("androidVersion", Build.VERSION.RELEASE)
                    .put("apiLevel", Build.VERSION.SDK_INT)
                    .put("appVersion", packageInfo.versionName ?: "unknown")
                    .put("agentActivity", PhoneAccessibilityService.instance?.agentActivityStatus()
                        ?: JSONObject().put("accessibilityServiceConnected", false).put("indicatorVisible", false))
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

    private data class AppDirectoryUsage(val bytes: Long, val files: Int, val truncated: Boolean)

    /** Counts metadata only in the app's own directories; never returns file names or contents. */
    private fun measureAppDirectory(root: File?): AppDirectoryUsage {
        if (root == null || !root.exists() || !root.isDirectory) return AppDirectoryUsage(0L, 0, false)
        val pending = ArrayDeque<Pair<File, Int>>()
        pending.add(root to 0)
        var bytes = 0L
        var files = 0
        var visited = 0
        var truncated = false
        while (pending.isNotEmpty()) {
            val (directory, depth) = pending.removeFirst()
            val children = directory.listFiles() ?: continue
            for (child in children) {
                if (Files.isSymbolicLink(child.toPath())) continue
                visited++
                if (visited > 10000) {
                    truncated = true
                    pending.clear()
                    break
                }
                when {
                    child.isFile -> {
                        bytes = (bytes + child.length()).coerceAtLeast(bytes)
                        files++
                    }
                    child.isDirectory && depth < 8 -> pending.add(child to depth + 1)
                    child.isDirectory -> truncated = true
                }
            }
        }
        return AppDirectoryUsage(bytes, files, truncated)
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

    private fun getInstalledAppBuildInfo(targetPackage: String): String {
        require(targetPackage.matches(Regex("^[A-Za-z0-9_]+(\\.[A-Za-z0-9_]+)+$"))) { "اسم حزمة التطبيق غير صالح" }
        val app = if (Build.VERSION.SDK_INT >= 33) packageManager.getApplicationInfo(targetPackage, android.content.pm.PackageManager.ApplicationInfoFlags.of(0))
            else @Suppress("DEPRECATION") packageManager.getApplicationInfo(targetPackage, 0)
        @Suppress("DEPRECATION")
        val signingFlags = if (AppBuildSnapshot.usesModernSigningInfo(Build.VERSION.SDK_INT))
            android.content.pm.PackageManager.GET_SIGNING_CERTIFICATES
        else android.content.pm.PackageManager.GET_SIGNATURES
        val info = if (Build.VERSION.SDK_INT >= 33) packageManager.getPackageInfo(targetPackage, android.content.pm.PackageManager.PackageInfoFlags.of(signingFlags.toLong()))
            else @Suppress("DEPRECATION") packageManager.getPackageInfo(targetPackage, signingFlags)
        val signatures = if (AppBuildSnapshot.usesModernSigningInfo(Build.VERSION.SDK_INT)) {
            info.signingInfo?.apkContentsSigners
        } else {
            @Suppress("DEPRECATION") info.signatures
        }
        val digests = signatures?.map { signature ->
            java.security.MessageDigest.getInstance("SHA-256").digest(signature.toByteArray())
                .joinToString(":") { byte -> "%02X".format(byte) }
        }?.toTypedArray()
        val snapshot = AppBuildSnapshot.create(
            app.targetSdkVersion, if (Build.VERSION.SDK_INT >= 24) app.minSdkVersion else 0,
            (app.flags and ApplicationInfo.FLAG_DEBUGGABLE) != 0,
            (app.flags and ApplicationInfo.FLAG_TEST_ONLY) != 0,
            (app.flags and ApplicationInfo.FLAG_ALLOW_BACKUP) != 0,
            (app.flags and ApplicationInfo.FLAG_USES_CLEARTEXT_TRAFFIC) != 0,
            digests
        )
        return JSONObject().put("packageName", targetPackage)
            .put("targetSdk", snapshot.targetSdk).put("minSdk", snapshot.minSdk)
            .put("debuggable", snapshot.debuggable).put("testOnly", snapshot.testOnly)
            .put("allowBackup", snapshot.allowBackup).put("usesCleartextTraffic", snapshot.usesCleartextTraffic)
            .put("signingSha256", org.json.JSONArray(snapshot.signingSha256))
            .put("truncated", snapshot.truncated).toString()
    }

    private fun getInstalledAppPermissions(targetPackage: String): String {
        require(targetPackage.matches(Regex("^[A-Za-z0-9_]+(\\.[A-Za-z0-9_]+)+$"))) { "اسم حزمة التطبيق غير صالح" }
        val info = if (Build.VERSION.SDK_INT >= 33) {
            packageManager.getPackageInfo(targetPackage, android.content.pm.PackageManager.PackageInfoFlags.of(android.content.pm.PackageManager.GET_PERMISSIONS.toLong()))
        } else {
            @Suppress("DEPRECATION") packageManager.getPackageInfo(targetPackage, android.content.pm.PackageManager.GET_PERMISSIONS)
        }
        val snapshot = AppPermissionSnapshot.create(info.requestedPermissions, info.requestedPermissionsFlags)
        val entries = org.json.JSONArray(snapshot.entries.map { entry ->
            JSONObject().put("name", entry.name).put("granted", entry.granted)
        })
        return JSONObject().put("packageName", targetPackage).put("count", snapshot.entries.size)
            .put("truncated", snapshot.truncated).put("permissions", entries).toString()
    }

    private fun getInstalledAppComponents(targetPackage: String): String {
        require(targetPackage.matches(Regex("^[A-Za-z0-9_]+(\\.[A-Za-z0-9_]+)+$"))) { "اسم حزمة التطبيق غير صالح" }
        val flags = android.content.pm.PackageManager.GET_ACTIVITIES or android.content.pm.PackageManager.GET_SERVICES or android.content.pm.PackageManager.GET_RECEIVERS or android.content.pm.PackageManager.GET_PROVIDERS
        val info = if (Build.VERSION.SDK_INT >= 33) packageManager.getPackageInfo(targetPackage, android.content.pm.PackageManager.PackageInfoFlags.of(flags.toLong()))
            else @Suppress("DEPRECATION") packageManager.getPackageInfo(targetPackage, flags)
        val snapshot = AppComponentSnapshot.create(
            info.activities?.map { it.name }?.toTypedArray(), info.services?.map { it.name }?.toTypedArray(),
            info.receivers?.map { it.name }?.toTypedArray(), info.providers?.map { it.name }?.toTypedArray()
        )
        fun array(values: List<String>) = org.json.JSONArray(values)
        return JSONObject().put("packageName", targetPackage)
            .put("activities", array(snapshot.activities)).put("services", array(snapshot.services))
            .put("receivers", array(snapshot.receivers)).put("providers", array(snapshot.providers))
            .put("truncated", snapshot.truncated).toString()
    }

    private fun getInstalledAppLaunchInfo(targetPackage: String): String {
        require(targetPackage.matches(Regex("^[A-Za-z0-9_]+(\\.[A-Za-z0-9_]+)+$"))) { "اسم حزمة التطبيق غير صالح" }
        val intent = packageManager.getLaunchIntentForPackage(targetPackage)
        val snapshot = AppLaunchSnapshot.create(intent?.action, intent?.component?.flattenToString(), intent?.categories?.toTypedArray())
        return JSONObject().put("packageName", targetPackage).put("launchable", snapshot.launchable)
            .put("action", snapshot.action ?: JSONObject.NULL).put("component", snapshot.component ?: JSONObject.NULL)
            .put("categories", org.json.JSONArray(snapshot.categories)).toString()
    }

    @Suppress("DEPRECATION")
    private fun getDeviceDisplayInfo(): String {
        val metrics = resources.displayMetrics
        val configuration = resources.configuration
        val rotation = getSystemService(android.view.WindowManager::class.java).defaultDisplay.rotation
        val rotationDegrees = when (rotation) {
            android.view.Surface.ROTATION_90 -> 90
            android.view.Surface.ROTATION_180 -> 180
            android.view.Surface.ROTATION_270 -> 270
            else -> 0
        }
        return JSONObject()
            .put("widthPixels", metrics.widthPixels)
            .put("heightPixels", metrics.heightPixels)
            .put("density", metrics.density.toDouble())
            .put("densityDpi", metrics.densityDpi)
            .put("scaledDensity", metrics.scaledDensity.toDouble())
            .put("fontScale", configuration.fontScale.toDouble())
            .put("rotationDegrees", rotationDegrees)
            .put("orientation", if (configuration.orientation == android.content.res.Configuration.ORIENTATION_LANDSCAPE) "landscape" else if (configuration.orientation == android.content.res.Configuration.ORIENTATION_PORTRAIT) "portrait" else "undefined")
            .put("locale", configuration.locale?.toLanguageTag() ?: "")
            .toString()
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
        require(AgentEndpoint.isApkUrlAllowed(apkUrl, BuildConfig.DEFAULT_ENDPOINT)) {
            "يسمح بتثبيت APK من نطاق بيئة التطبيق الحالية فقط"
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
            require(AgentEndpoint.isApkUrlAllowed(response.request.url.toString(), BuildConfig.DEFAULT_ENDPOINT)) { "رابط APK أعاد توجيهاً إلى نطاق غير مسموح" }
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
        screenStreamClient.closeAsync()
        super.onDestroy()
    }
    override fun onBind(intent: Intent?): IBinder? = null
    companion object { private const val TAG = "MomkenPhoneAgent"; private const val CHANNEL = "momken_phone_agent"; private const val APP_ACTION_CHANNEL = "momken_phone_agent_app_actions"; private val JSON = "application/json; charset=utf-8".toMediaType() }
}
