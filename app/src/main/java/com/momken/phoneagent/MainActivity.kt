package com.momken.phoneagent

import android.Manifest
import android.content.Intent
import android.content.ClipData
import android.content.ClipboardManager
import android.content.BroadcastReceiver
import android.content.IntentFilter
import android.content.Context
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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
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
    private val themeMode = mutableStateOf(AppThemePolicy.SYSTEM)
    private val busy = mutableStateOf(false)
    private val message = mutableStateOf("")
    private val lastCrashReport = mutableStateOf<String?>(null)
    private val showAccessibilityDisclosure = mutableStateOf(false)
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
                message.value = getString(R.string.screen_capture_permission_granted)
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


    override fun attachBaseContext(newBase: Context) {
        val systemLanguage = newBase.resources.configuration.locales[0].language
        val initialLanguage = AppLocalePolicy.initialLanguage(systemLanguage)
        val language = newBase.getSharedPreferences("agent", MODE_PRIVATE).getString("app_language", initialLanguage) ?: initialLanguage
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
        val agentPrefs = getSharedPreferences("agent", MODE_PRIVATE)
        themeMode.value = AppThemePolicy.normalize(agentPrefs.getString("theme_mode", AppThemePolicy.SYSTEM))
        val savedEndpoint = agentPrefs.getString("endpoint", null)
        val environmentEndpoint = AgentEndpoint.migrateKnownEnvironmentEndpoint(savedEndpoint, BuildConfig.DEFAULT_ENDPOINT)
        if (environmentEndpoint != savedEndpoint) agentPrefs.edit().putString("endpoint", environmentEndpoint).apply()
        clearLegacyCredential()
        if (Build.VERSION.SDK_INT >= 33 && checkSelfPermission(Manifest.permission.POST_NOTIFICATIONS) != PackageManager.PERMISSION_GRANTED) {
            notificationPermission.launch(Manifest.permission.POST_NOTIFICATIONS)
        }
        setContent {
            PhoneAgentRoot(
                paired = paired.value,
                enabled = enabled.value,
                mode = mode.value,
                busy = busy.value,
                message = message.value,
                deviceId = getSharedPreferences("agent", MODE_PRIVATE).getString("device_id", null),
                version = BuildConfig.VERSION_NAME,
                screenQuality = screenQuality.value,
                themeMode = themeMode.value,
                crashReport = lastCrashReport.value,
                diagnostics = CrashDiagnostics.readEvents(this@MainActivity),
                onPair = { beginPairing() },
                onStartStop = { if (enabled.value) stopAgent() else startAgent() },
                onModeChange = { setMode(it) },
                onPermissions = { action ->
                    when (action) {
                        "accessibility" -> {
                            val accepted = getSharedPreferences("agent", MODE_PRIVATE).getBoolean("accessibility_disclosure_accepted_v1", false)
                            if (AccessibilityDisclosurePolicy.shouldShowDisclosure(accepted)) showAccessibilityDisclosure.value = true
                            else openPermission()
                        }
                        "screen" -> requestScreenCaptureFromPermissions()
                        "background" -> requestBackgroundPermission()
                    }
                },
                onCopyDiagnostics = {
                    val report = "${lastCrashReport.value.orEmpty()}\n\n--- Screen capture events ---\n${CrashDiagnostics.readEvents(this@MainActivity)}"
                    getSystemService(ClipboardManager::class.java).setPrimaryClip(ClipData.newPlainText("Momken diagnostics", report))
                    message.value = getString(R.string.diagnostics_copied)
                },
                onDisconnect = { disconnectDevice() },
                onQualityChange = { value ->
                    screenQuality.value = value
                    getSharedPreferences("agent", MODE_PRIVATE).edit().putString("screen_quality_mode", value).apply()
                    message.value = getString(R.string.screen_quality_saved)
                },
                onLanguageChange = { toggleLanguage() },
                onThemeChange = { value ->
                    val normalized = AppThemePolicy.normalize(value)
                    themeMode.value = normalized
                    getSharedPreferences("agent", MODE_PRIVATE).edit().putString("theme_mode", normalized).apply()
                }
            )
            if (showAccessibilityDisclosure.value) {
                MomkenPhoneAgentTheme(themeMode.value) {
                    AlertDialog(
                    onDismissRequest = { showAccessibilityDisclosure.value = false },
                    title = { Text(stringResource(R.string.accessibility_disclosure_title), fontWeight = FontWeight.Bold) },
                    text = {
                        Column(Modifier.heightIn(max = 360.dp).verticalScroll(rememberScrollState())) {
                            Text(stringResource(R.string.accessibility_disclosure_message), style = MaterialTheme.typography.bodyMedium)
                            Spacer(Modifier.height(12.dp))
                            Text(stringResource(R.string.accessibility_disclosure_warning), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.error)
                        }
                    },
                    confirmButton = {
                        TextButton(onClick = {
                            getSharedPreferences("agent", MODE_PRIVATE).edit().putBoolean("accessibility_disclosure_accepted_v1", true).apply()
                            showAccessibilityDisclosure.value = false
                            openPermission()
                        }) { Text(stringResource(R.string.accessibility_disclosure_accept)) }
                    },
                    dismissButton = {
                        TextButton(onClick = { showAccessibilityDisclosure.value = false }) { Text(stringResource(R.string.close)) }
                    }
                    )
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
                    .putString("endpoint", BuildConfig.DEFAULT_ENDPOINT)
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

    private fun openPermission() {
        try {
            startActivity(Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS))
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
