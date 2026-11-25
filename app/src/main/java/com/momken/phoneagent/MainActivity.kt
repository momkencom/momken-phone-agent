package com.momken.phoneagent

import android.Manifest
import android.content.Intent
import android.content.ClipData
import android.content.ClipboardManager
import android.content.BroadcastReceiver
import android.content.IntentFilter
import android.content.Context
import android.content.ComponentName
import android.app.admin.DevicePolicyManager
import android.os.PowerManager
import android.util.Log
import android.content.res.Configuration
import java.util.Locale
import android.content.pm.PackageManager
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.media.projection.MediaProjectionManager
import androidx.activity.ComponentActivity
import androidx.core.content.ContextCompat
import androidx.activity.compose.setContent
import androidx.activity.result.contract.ActivityResultContracts
import androidx.lifecycle.lifecycleScope
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import com.momken.phoneagent.agent.AgentForegroundService
import com.momken.phoneagent.agent.ControlModePolicy
import com.momken.phoneagent.agent.ScreenCaptureService
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class MainActivity : ComponentActivity() {
    private val paired = mutableStateOf(false)
    private val enabled = mutableStateOf(false)
    private val mode = mutableStateOf(ControlModePolicy.READ_ONLY)
    private val screenQuality = mutableStateOf("auto")
    private val busy = mutableStateOf(false)
    private val message = mutableStateOf("")
    private val lastCrashReport = mutableStateOf<String?>(null)
    private val showPermissionsDialog = mutableStateOf(false)
    private var pendingFullControlConsent = false
    private val screenCapture = registerForActivityResult(ActivityResultContracts.StartActivityForResult()) { result ->
        Log.i("MomkenScreen", "MediaProjection result=${result.resultCode}, data=${result.data != null}, pendingFullControl=$pendingFullControlConsent")
        CrashDiagnostics.record(this, "Projection consent result=${result.resultCode}, data=${result.data != null}, pendingFullControl=$pendingFullControlConsent")
        if (result.resultCode == RESULT_OK && result.data != null) {
            try {
                val service = Intent(this, ScreenCaptureService::class.java)
                    .putExtra(ScreenCaptureService.EXTRA_RESULT_CODE, result.resultCode)
                    .putExtra(ScreenCaptureService.EXTRA_DATA, result.data)
                if (Build.VERSION.SDK_INT >= 26) startForegroundService(service) else startService(service)
                CrashDiagnostics.record(this, "Requested ScreenCaptureService start after user consent")
                message.value = "تم منح الإذن؛ جارٍ تشغيل خدمة مشاركة الشاشة..."
            } catch (error: Exception) {
                Log.e("MomkenScreen", "Unable to start MediaProjection service", error)
                CrashDiagnostics.record(this, "Activity failed to start capture service: ${error.stackTraceToString()}")
                if (pendingFullControlConsent) {
                    getSharedPreferences("agent", MODE_PRIVATE).edit().putString("control_mode", ControlModePolicy.READ_ONLY).apply()
                    mode.value = ControlModePolicy.READ_ONLY
                }
                message.value = getString(R.string.screen_share_start_failed, error.message ?: "")
            }
        } else {
            Log.w("MomkenScreen", "MediaProjection consent denied or cancelled")
            if (pendingFullControlConsent) {
                getSharedPreferences("agent", MODE_PRIVATE).edit().putString("control_mode", ControlModePolicy.READ_ONLY).apply()
                mode.value = ControlModePolicy.READ_ONLY
                message.value = getString(R.string.full_control_needs_screen_permission)
            } else message.value = getString(R.string.screen_share_denied)
        }
        if (result.resultCode != RESULT_OK || result.data == null) pendingFullControlConsent = false
    }
    private val screenCaptureStatusReceiver = object : BroadcastReceiver() {
        override fun onReceive(context: Context, intent: Intent) {
            val started = intent.getBooleanExtra(ScreenCaptureService.EXTRA_STARTED, false)
            val prefs = getSharedPreferences("agent", MODE_PRIVATE)
            if (started) {
                val nextMode = ControlModePolicy.modeAfterScreenCaptureStart(
                    if (pendingFullControlConsent) ControlModePolicy.FULL_CONTROL else mode.value, true
                )
                if (pendingFullControlConsent) {
                    prefs.edit().putString("control_mode", nextMode).apply()
                    mode.value = nextMode
                    message.value = getString(R.string.full_control_screen_ready)
                } else {
                    message.value = getString(R.string.screen_share_enabled)
                }
            } else {
                val detail = intent.getStringExtra(ScreenCaptureService.EXTRA_ERROR).orEmpty()
                if (pendingFullControlConsent || mode.value == ControlModePolicy.FULL_CONTROL) {
                    val safeMode = ControlModePolicy.modeAfterScreenCaptureStart(ControlModePolicy.FULL_CONTROL, false)
                    prefs.edit().putString("control_mode", safeMode).apply()
                    mode.value = safeMode
                }
                CrashDiagnostics.record(context, "Capture service reported failure: $detail")
                message.value = if (detail.isBlank()) getString(R.string.screen_share_start_failed, "unknown") else detail
            }
            pendingFullControlConsent = false
        }
    }
    private val notificationPermission = registerForActivityResult(ActivityResultContracts.RequestPermission()) { granted ->
        message.value = getString(if (granted) R.string.notifications_granted else R.string.notifications_denied)
    }
    private val phoneDataPermissions = registerForActivityResult(ActivityResultContracts.RequestMultiplePermissions()) { grants ->
        val granted = grants.filterValues { it }.keys.size
        message.value = if (granted > 0) "تم منح $granted من صلاحيات بيانات الهاتف" else "لم يتم منح صلاحيات بيانات الهاتف"
    }
    private val folderPicker = registerForActivityResult(ActivityResultContracts.OpenDocumentTree()) { uri ->
        if (uri != null) {
            contentResolver.takePersistableUriPermission(uri, Intent.FLAG_GRANT_READ_URI_PERMISSION or Intent.FLAG_GRANT_WRITE_URI_PERMISSION)
            getSharedPreferences("agent", MODE_PRIVATE).edit().putString("folder_uri", uri.toString()).apply()
            message.value = getString(R.string.folder_saved)
        }
    }

    override fun attachBaseContext(newBase: Context) {
        val language = newBase.getSharedPreferences("agent", MODE_PRIVATE).getString("app_language", "ar") ?: "ar"
        val config = Configuration(newBase.resources.configuration)
        config.setLocale(Locale.forLanguageTag(language))
        super.attachBaseContext(newBase.createConfigurationContext(config))
    }

    override fun onResume() {
        super.onResume()
        CrashDiagnostics.record(this, "MainActivity onResume; captureSession=${ScreenCaptureService.hasSession()}")
        paired.value = DeviceCredentialStore.hasCredential(this)
        val prefs = getSharedPreferences("agent", MODE_PRIVATE)
        enabled.value = prefs.getBoolean("enabled", false) && paired.value
        mode.value = prefs.getString("control_mode", ControlModePolicy.READ_ONLY) ?: ControlModePolicy.READ_ONLY
        screenQuality.value = prefs.getString("screen_quality_mode", "auto") ?: "auto"
        if (ScreenCaptureService.hasSession()) message.value = getString(R.string.screen_share_enabled)
        else if (mode.value == ControlModePolicy.FULL_CONTROL) {
            mode.value = ControlModePolicy.READ_ONLY
            prefs.edit().putString("control_mode", ControlModePolicy.READ_ONLY).apply()
        }
    }

    override fun onDestroy() {
        runCatching { unregisterReceiver(screenCaptureStatusReceiver) }
        CrashDiagnostics.record(this, "MainActivity onDestroy")
        super.onDestroy()
    }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        lastCrashReport.value = CrashDiagnostics.readLastCrash(this)
        val statusFilter = IntentFilter(ScreenCaptureService.ACTION_STATUS)
        if (Build.VERSION.SDK_INT >= 33) ContextCompat.registerReceiver(this, screenCaptureStatusReceiver, statusFilter, ContextCompat.RECEIVER_NOT_EXPORTED)
        else @Suppress("DEPRECATION") registerReceiver(screenCaptureStatusReceiver, statusFilter)
        clearLegacyCredential()
        if (Build.VERSION.SDK_INT >= 33 && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            notificationPermission.launch(Manifest.permission.POST_NOTIFICATIONS)
        }
        setContent {
            MaterialTheme(colorScheme = lightColorScheme(
                primary = MaterialTheme.colorScheme.primary,
                secondary = MaterialTheme.colorScheme.secondary,
                surface = MaterialTheme.colorScheme.surface
            )) {
                Surface(Modifier.fillMaxSize(), color = MaterialTheme.colorScheme.surface) {
                    Column(
                        Modifier.fillMaxSize().padding(horizontal = 24.dp, vertical = 18.dp),
                        horizontalAlignment = Alignment.CenterHorizontally
                    ) {
                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                                Box(Modifier.size(42.dp).clip(RoundedCornerShape(14.dp)).background(MaterialTheme.colorScheme.primaryContainer), contentAlignment = Alignment.Center) {
                                    Text("M", color = MaterialTheme.colorScheme.primary, fontWeight = FontWeight.Bold, style = MaterialTheme.typography.titleLarge)
                                }
                                Column {
                                    Text(stringResource(R.string.app_name), style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
                                    Text(stringResource(R.string.app_subtitle), style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                                }
                            }
                            TextButton(onClick = { toggleLanguage() }) { Text(stringResource(R.string.language_switch)) }
                        }
                        Spacer(Modifier.weight(1f))
                        Box(
                            Modifier.size(104.dp).clip(CircleShape).background(if (enabled.value) MaterialTheme.colorScheme.primaryContainer else MaterialTheme.colorScheme.surfaceVariant),
                            contentAlignment = Alignment.Center
                        ) {
                            Text("M", modifier = Modifier, color = if (enabled.value) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.onSurfaceVariant, fontWeight = FontWeight.Bold, style = MaterialTheme.typography.displaySmall)
                        }
                        Spacer(Modifier.height(22.dp))
                        Text(
                            text = when { !paired.value -> stringResource(R.string.link_title); enabled.value -> stringResource(R.string.device_running); else -> stringResource(R.string.device_stopped) },
                            style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.Bold, textAlign = TextAlign.Center
                        )
                        Spacer(Modifier.height(8.dp))
                        Text(
                            text = when { !paired.value -> stringResource(R.string.link_description); enabled.value -> stringResource(R.string.running_description); else -> stringResource(R.string.stopped_description) },
                            style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant, textAlign = TextAlign.Center
                        )
                        Spacer(Modifier.height(28.dp))
                        if (paired.value) {
                            Text(stringResource(R.string.permission_mode), style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.SemiBold)
                            Spacer(Modifier.height(10.dp))
                            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                                ModeCard(Modifier.weight(1f), stringResource(R.string.read_only), stringResource(R.string.read_only_description), mode.value == ControlModePolicy.READ_ONLY, !busy.value) {
                                    setMode(ControlModePolicy.READ_ONLY)
                                }
                                ModeCard(Modifier.weight(1f), stringResource(R.string.full_control), stringResource(R.string.full_control_description), mode.value == ControlModePolicy.FULL_CONTROL, !busy.value) {
                                    setMode(ControlModePolicy.FULL_CONTROL)
                                }
                            }
                            Spacer(Modifier.height(22.dp))
                        }
                        Button(
                            onClick = {
                                when {
                                    !paired.value -> beginPairing()
                                    enabled.value -> stopAgent()
                                    else -> startAgent()
                                }
                            },
                            enabled = !busy.value,
                            modifier = Modifier.fillMaxWidth().height(64.dp),
                            shape = RoundedCornerShape(20.dp),
                            colors = ButtonDefaults.buttonColors(containerColor = if (enabled.value) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.primary)
                        ) {
                            if (busy.value) CircularProgressIndicator(Modifier.size(22.dp), strokeWidth = 2.dp, color = MaterialTheme.colorScheme.onPrimary)
                            else Text("⏻", style = MaterialTheme.typography.titleLarge)
                            Spacer(Modifier.width(10.dp))
                            Text(
                                when { !paired.value -> stringResource(R.string.link_and_start); enabled.value -> stringResource(R.string.stop_device); else -> stringResource(R.string.start_device) },
                                style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold
                            )
                        }
                        if (showPermissionsDialog.value) {
                            AlertDialog(
                                onDismissRequest = { showPermissionsDialog.value = false },
                                title = { Text(stringResource(R.string.permissions)) },
                                text = {
                                    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                                        PermissionAction(stringResource(R.string.accessibility)) { showPermissionsDialog.value = false; openPermission(0) }
                                        PermissionAction(stringResource(R.string.notification_permission)) { showPermissionsDialog.value = false; requestNotificationPermission() }
                                        PermissionAction(stringResource(R.string.notifications)) { showPermissionsDialog.value = false; openPermission(1) }
                                        PermissionAction(stringResource(R.string.phone_data_permissions)) { showPermissionsDialog.value = false; requestPhoneDataPermissions() }
                                        Text("جودة مشاركة الشاشة / Screen quality", style = MaterialTheme.typography.labelLarge)
                                        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                                            listOf("auto" to "Auto", "hd" to "HD", "smooth" to "Smooth").forEach { (value, label) ->
                                                FilterChip(selected = screenQuality.value == value, onClick = {
                                                    screenQuality.value = value
                                                    getSharedPreferences("agent", MODE_PRIVATE).edit().putString("screen_quality_mode", value).apply()
                                                    message.value = "تم اختيار $label؛ سيُطبّق عند بدء جلسة مشاركة الشاشة التالية"
                                                }, label = { Text(label) })
                                            }
                                        }
                                        PermissionAction(stringResource(R.string.screen_capture)) { showPermissionsDialog.value = false; requestScreenCaptureFromPermissions() }
                                        PermissionAction(stringResource(R.string.folder_access)) { showPermissionsDialog.value = false; folderPicker.launch(null) }
                                        PermissionAction(stringResource(R.string.device_administration)) { showPermissionsDialog.value = false; requestDeviceAdmin() }
                                        PermissionAction(stringResource(R.string.background_permission)) { showPermissionsDialog.value = false; requestBackgroundPermission() }
                                        PermissionAction(stringResource(R.string.app_settings)) { showPermissionsDialog.value = false; openPermission(4) }
                                    }
                                },
                                confirmButton = { TextButton(onClick = { showPermissionsDialog.value = false }) { Text(stringResource(R.string.close)) } }
                            )
                        }
                        if (message.value.isNotBlank()) {
                            Spacer(Modifier.height(12.dp))
                            Text(message.value, color = MaterialTheme.colorScheme.onSurfaceVariant, style = MaterialTheme.typography.bodySmall, textAlign = TextAlign.Center)
                        }
                        if (lastCrashReport.value != null) {
                            Spacer(Modifier.height(8.dp))
                            Text("تم رصد إغلاق غير متوقع في تشغيل سابق. أرسل تقرير الخطأ للمطور.", color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall, textAlign = TextAlign.Center)
                        }
                        TextButton(onClick = {
                            val report = "${lastCrashReport.value.orEmpty()}\n\n--- Screen capture events ---\n${CrashDiagnostics.readEvents(this@MainActivity)}"
                            getSystemService(ClipboardManager::class.java).setPrimaryClip(ClipData.newPlainText("Momken diagnostics", report))
                            message.value = "تم نسخ سجل التشخيص؛ أرسله هنا"
                        }) { Text("نسخ سجل التشخيص") }
                        Spacer(Modifier.height(16.dp))
                        if (paired.value) {
                            TextButton(onClick = { showPermissionsDialog.value = true }) { Text(stringResource(R.string.permissions)) }
                            TextButton(onClick = { disconnectDevice() }, enabled = !busy.value) { Text(stringResource(R.string.disconnect_device), color = MaterialTheme.colorScheme.error) }
                        }
                        Spacer(Modifier.weight(1f))
                        Text(stringResource(R.string.security_footer), style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant, textAlign = TextAlign.Center)
                    }
                }
            }
        }
    }

    private fun clearLegacyCredential() {
        val prefs = getSharedPreferences("agent", MODE_PRIVATE)
        // v0.1.5 used one shared manually-entered bearer. Discard it so each phone receives its own web-approved credential.
        if (!DeviceCredentialStore.hasCredential(this) && prefs.contains("device_key")) {
            prefs.edit().remove("device_key").putBoolean("enabled", false).apply()
        }
        if (!prefs.contains("control_mode")) prefs.edit().putString("control_mode", ControlModePolicy.READ_ONLY).apply()
    }

    private fun beginPairing() {
        if (busy.value) return
        busy.value = true
        message.value = getString(R.string.pairing_starting)
        lifecycleScope.launch {
            try {
                val client = DevicePairingClient(this@MainActivity)
                val started = withContext(Dispatchers.IO) { client.start() }
                startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(started.verificationUri)))
                message.value = getString(R.string.pairing_waiting, started.userCode)
                val result = withContext(Dispatchers.IO) {
                    client.awaitApproval(started) { runOnUiThread { message.value = getString(R.string.pairing_waiting, started.userCode) } }
                }
                DeviceCredentialStore.save(this@MainActivity, result.token)
                getSharedPreferences("agent", MODE_PRIVATE).edit()
                    .putString("endpoint", "https://dev.phone.momken.com")
                    .putString("device_id", result.deviceId)
                    .putString("control_mode", ControlModePolicy.READ_ONLY)
                    .putBoolean("enabled", true).apply()
                startForegroundService(Intent(this@MainActivity, AgentForegroundService::class.java))
                paired.value = true; enabled.value = true; mode.value = ControlModePolicy.READ_ONLY
                message.value = getString(R.string.pairing_complete)
            } catch (error: Exception) {
                message.value = error.message ?: getString(R.string.pairing_failed)
            } finally { busy.value = false }
        }
    }

    private fun setMode(value: String) {
        if (ControlModePolicy.requiresScreenCaptureConsent(value)) {
            if (ScreenCaptureService.hasSession()) {
                mode.value = value
                getSharedPreferences("agent", MODE_PRIVATE).edit().putString("control_mode", value).apply()
                message.value = getString(R.string.full_control_screen_ready)
            } else {
                pendingFullControlConsent = true
                message.value = getString(R.string.full_control_screen_consent)
                try {
                    Log.i("MomkenScreen", "Launching MediaProjection consent for full-control mode")
                    screenCapture.launch(getSystemService(MediaProjectionManager::class.java).createScreenCaptureIntent())
                } catch (error: Exception) {
                    Log.e("MomkenScreen", "Could not launch MediaProjection consent", error)
                    pendingFullControlConsent = false
                    message.value = getString(R.string.screen_share_start_failed, error.message ?: "")
                }
            }
            return
        }
        pendingFullControlConsent = false
        mode.value = value
        getSharedPreferences("agent", MODE_PRIVATE).edit().putString("control_mode", value).apply()
        message.value = ""
    }

    private fun startAgent() {
        getSharedPreferences("agent", MODE_PRIVATE).edit().putBoolean("enabled", true).apply()
        startForegroundService(Intent(this, AgentForegroundService::class.java))
        enabled.value = true; message.value = getString(R.string.device_started)
    }

    private fun stopAgent() {
        getSharedPreferences("agent", MODE_PRIVATE).edit().putBoolean("enabled", false).apply()
        stopService(Intent(this, AgentForegroundService::class.java))
        stopService(Intent(this, ScreenCaptureService::class.java))
        enabled.value = false; message.value = getString(R.string.device_stopped_message)
    }

    private fun disconnectDevice() {
        val token = DeviceCredentialStore.read(this) ?: return
        busy.value = true
        lifecycleScope.launch {
            try { withContext(Dispatchers.IO) { DevicePairingClient(this@MainActivity).revoke(token) } }
            catch (error: Exception) { message.value = error.message ?: getString(R.string.disconnect_failed); busy.value = false; return@launch }
            stopService(Intent(this@MainActivity, AgentForegroundService::class.java))
            stopService(Intent(this@MainActivity, ScreenCaptureService::class.java))
            getSharedPreferences("agent", MODE_PRIVATE).edit().putBoolean("enabled", false).remove("device_id").apply()
            DeviceCredentialStore.clear(this@MainActivity)
            paired.value = false; enabled.value = false; busy.value = false
            message.value = getString(R.string.device_disconnected)
        }
    }

    private fun openPermission(which: Int) {
        try {
            when (which) {
                0 -> startActivity(Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS))
                1 -> startActivity(Intent("android.settings.ACTION_NOTIFICATION_LISTENER_SETTINGS"))
                4 -> startActivity(Intent(Settings.ACTION_APPLICATION_DETAILS_SETTINGS, Uri.parse("package:$packageName")))
            }
        } catch (error: Exception) {
            message.value = getString(R.string.permission_screen_unavailable, error.message ?: "")
        }
    }

    private fun requestScreenCaptureFromPermissions() {
        pendingFullControlConsent = false
        try {
            screenCapture.launch(getSystemService(MediaProjectionManager::class.java).createScreenCaptureIntent())
        } catch (error: Exception) {
            message.value = getString(R.string.screen_share_start_failed, error.message ?: "")
        }
    }

    private fun requestPhoneDataPermissions() {
        val permissions = mutableListOf(
            Manifest.permission.READ_CONTACTS,
            Manifest.permission.READ_SMS,
            Manifest.permission.READ_CALL_LOG
        )
        if (Build.VERSION.SDK_INT >= 33) {
            permissions += Manifest.permission.READ_MEDIA_IMAGES
            permissions += Manifest.permission.READ_MEDIA_VIDEO
            permissions += Manifest.permission.READ_MEDIA_AUDIO
            if (Build.VERSION.SDK_INT >= 34) permissions += Manifest.permission.READ_MEDIA_VISUAL_USER_SELECTED
        } else {
            permissions += Manifest.permission.READ_EXTERNAL_STORAGE
        }
        val missing = permissions.filter { checkSelfPermission(it) != PackageManager.PERMISSION_GRANTED }
        if (missing.isEmpty()) message.value = "صلاحيات بيانات الهاتف مفعّلة بالفعل"
        else phoneDataPermissions.launch(missing.toTypedArray())
    }

    private fun requestNotificationPermission() {
        if (Build.VERSION.SDK_INT >= 33 && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            notificationPermission.launch(Manifest.permission.POST_NOTIFICATIONS)
        } else message.value = getString(R.string.notifications_granted)
    }

    private fun requestBackgroundPermission() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
            val power = getSystemService(PowerManager::class.java)
            if (power.isIgnoringBatteryOptimizations(packageName)) {
                message.value = getString(R.string.background_permission_granted)
                return
            }
            try { startActivity(Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS, Uri.parse("package:$packageName"))) }
            catch (error: Exception) { message.value = getString(R.string.permission_screen_unavailable, error.message ?: "") }
        }
    }

    private fun requestDeviceAdmin() {
        val component = ComponentName(this, com.momken.phoneagent.admin.MomkenDeviceAdminReceiver::class.java)
        val manager = getSystemService(DevicePolicyManager::class.java)
        if (manager.isAdminActive(component)) {
            message.value = getString(R.string.device_admin_active)
            return
        }
        val intent = Intent(DevicePolicyManager.ACTION_ADD_DEVICE_ADMIN).apply {
            putExtra(DevicePolicyManager.EXTRA_DEVICE_ADMIN, component)
            putExtra(DevicePolicyManager.EXTRA_ADD_EXPLANATION, getString(R.string.device_admin_explanation))
        }
        try { startActivity(intent) } catch (error: Exception) {
            message.value = getString(R.string.permission_screen_unavailable, error.message ?: "")
        }
    }

    private fun toggleLanguage() {
        val current = getSharedPreferences("agent", MODE_PRIVATE).getString("app_language", resources.configuration.locales[0].language) ?: "ar"
        val next = if (current == "ar") "en" else "ar"
        getSharedPreferences("agent", MODE_PRIVATE).edit().putString("app_language", next).apply()
        recreate()
    }
}

@Composable
private fun PermissionAction(title: String, onClick: () -> Unit) {
    TextButton(onClick = onClick, modifier = Modifier.fillMaxWidth()) {
        Text(title, modifier = Modifier.fillMaxWidth(), textAlign = TextAlign.Start)
    }
}

@Composable
private fun ModeCard(modifier: Modifier, title: String, description: String, selected: Boolean, enabled: Boolean, onClick: () -> Unit) {
    OutlinedCard(onClick = onClick, enabled = enabled, modifier = modifier, colors = CardDefaults.outlinedCardColors(
        containerColor = if (selected) MaterialTheme.colorScheme.primaryContainer else MaterialTheme.colorScheme.surface
    ), border = CardDefaults.outlinedCardBorder(enabled).copy(width = if (selected) 2.dp else 1.dp)) {
        Column(Modifier.padding(12.dp), horizontalAlignment = Alignment.CenterHorizontally) {
            Text(title, style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold, textAlign = TextAlign.Center)
            Spacer(Modifier.height(4.dp))
            Text(description, style = MaterialTheme.typography.labelSmall, textAlign = TextAlign.Center, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}
