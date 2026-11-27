package com.momken.phoneagent

import com.momken.phoneagent.agent.ControlModePolicy

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Menu
import androidx.compose.runtime.Composable
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalLayoutDirection
import androidx.compose.ui.unit.LayoutDirection
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import kotlinx.coroutines.launch
import androidx.compose.ui.unit.dp

@Composable
internal fun PhoneAgentRoot(
    paired: Boolean,
    enabled: Boolean,
    mode: String,
    busy: Boolean,
    message: String,
    deviceId: String?,
    version: String,
    screenQuality: String,
    themeMode: String,
    crashReport: String?,
    diagnostics: String,
    onPair: () -> Unit,
    onStartStop: () -> Unit,
    onModeChange: (String) -> Unit,
    onPermissions: (String) -> Unit,
    onCopyDiagnostics: () -> Unit,
    onDisconnect: () -> Unit,
    onQualityChange: (String) -> Unit,
    onLanguageChange: () -> Unit,
    onThemeChange: (String) -> Unit
) {
    val selected = androidx.compose.runtime.remember { androidx.compose.runtime.mutableIntStateOf(0) }
    val section = AppSection.fromIndex(selected.intValue)
    val drawerState = rememberDrawerState(DrawerValue.Closed)
    val scope = rememberCoroutineScope()
    val language = LocalConfiguration.current.locales[0].language
    CompositionLocalProvider(LocalLayoutDirection provides if (AppLocalePolicy.isRtl(language)) LayoutDirection.Rtl else LayoutDirection.Ltr) {
        MomkenPhoneAgentTheme(themeMode) {
            val colors = MaterialTheme.colorScheme
            ModalNavigationDrawer(
                drawerState = drawerState,
                drawerContent = {
                    ModalDrawerSheet {
                        Row(
                            Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 24.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(12.dp)
                        ) {
                            Box(Modifier.size(44.dp).clip(RoundedCornerShape(14.dp)).background(colors.primary), contentAlignment = Alignment.Center) {
                                Text("M", color = colors.onPrimary, fontWeight = FontWeight.ExtraBold, style = MaterialTheme.typography.titleLarge)
                            }
                            Column {
                                Text("Momken", style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
                                Text(tx("إدارة وكيل الجهاز", "Phone Agent"), style = MaterialTheme.typography.labelSmall, color = colors.onSurfaceVariant)
                            }
                        }
                        HorizontalDivider(color = colors.outlineVariant)
                        val items = listOf(
                            Triple(tx("الرئيسية", "Home"), "⌂", AppSection.HOME),
                            Triple(tx("الصلاحيات", "Permissions"), "✓", AppSection.PERMISSIONS),
                            Triple(tx("السجلات", "Logs"), "≡", AppSection.LOGS),
                            Triple(tx("الحساب", "Account"), "◎", AppSection.ACCOUNT),
                            Triple(tx("الإعدادات", "Settings"), "⚙", AppSection.SETTINGS)
                        )
                        Column(Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 12.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                            items.forEach { item ->
                                NavigationDrawerItem(
                                    label = { Text(item.first, fontWeight = if (section == item.third) FontWeight.SemiBold else FontWeight.Normal) },
                                    selected = section == item.third,
                                    onClick = {
                                        selected.intValue = item.third.ordinal
                                        scope.launch { drawerState.close() }
                                    },
                                    icon = { Text(item.second, style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold) },
                                    shape = RoundedCornerShape(14.dp)
                                )
                            }
                        }
                    }
                }
            ) {
                Scaffold(containerColor = colors.background) { padding ->
                    Column(Modifier.fillMaxSize().padding(padding)) {
                        val homeButtonLabel = tx("العودة للرئيسية", "Go to Home")
                        Row(
                            Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 6.dp),
                            verticalAlignment = Alignment.CenterVertically,
                            horizontalArrangement = Arrangement.spacedBy(8.dp)
                        ) {
                            IconButton(onClick = { scope.launch { drawerState.open() } }) {
                                Icon(Icons.Filled.Menu, contentDescription = tx("فتح القائمة", "Open menu"), tint = colors.onSurface)
                            }
                            IconButton(
                                onClick = { selected.intValue = AppSection.HOME.ordinal },
                                modifier = Modifier.semantics { contentDescription = homeButtonLabel }
                            ) {
                                Box(Modifier.size(38.dp).clip(RoundedCornerShape(12.dp)).background(colors.primary), contentAlignment = Alignment.Center) {
                                    Text("M", color = colors.onPrimary, fontWeight = FontWeight.ExtraBold, style = MaterialTheme.typography.titleMedium)
                                }
                            }
                        }
                        when (section) {
                            AppSection.HOME -> HomeScreen(
                                Modifier.weight(1f), paired, enabled, mode, busy, message,
                                onPair, onStartStop, onModeChange,
                                onOpenPermissions = { selected.intValue = AppSection.PERMISSIONS.ordinal },
                                onOpenLogs = { selected.intValue = AppSection.LOGS.ordinal }
                            )
                            AppSection.PERMISSIONS -> PermissionsScreen(Modifier.weight(1f), onPermissions, screenQuality, onQualityChange, message)
                            AppSection.LOGS -> LogsScreen(Modifier.weight(1f), crashReport, diagnostics, onCopyDiagnostics)
                            AppSection.ACCOUNT -> AccountScreen(Modifier.weight(1f), paired, enabled, deviceId, version, onDisconnect)
                            AppSection.SETTINGS -> SettingsScreen(Modifier.weight(1f), screenQuality, onQualityChange, themeMode, onThemeChange, onLanguageChange, version)
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun tx(arabic: String, english: String): String =
    AppLocalePolicy.text(LocalConfiguration.current.locales[0].language, arabic, english)

@Composable
private fun ScreenColumn(modifier: Modifier = Modifier, content: @Composable ColumnScope.() -> Unit) {
    Column(modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp, vertical = 18.dp), verticalArrangement = Arrangement.spacedBy(14.dp), content = content)
}

@Composable
private fun ScreenHeading(title: String, subtitle: String) {
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(title, style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.Bold)
        Text(subtitle, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

@Composable
private fun HomeScreen(
    modifier: Modifier, paired: Boolean, enabled: Boolean, mode: String, busy: Boolean, message: String,
    onPair: () -> Unit, onStartStop: () -> Unit, onModeChange: (String) -> Unit,
    onOpenPermissions: () -> Unit, onOpenLogs: () -> Unit
) {
    ScreenColumn(modifier) {
        Card(colors = CardDefaults.cardColors(containerColor = if (enabled) MaterialTheme.colorScheme.primaryContainer else MaterialTheme.colorScheme.surface), border = androidx.compose.foundation.BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant), shape = RoundedCornerShape(18.dp)) {
            Column(Modifier.fillMaxWidth().padding(20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Box(Modifier.size(10.dp).clip(CircleShape).background(if (enabled) MaterialTheme.colorScheme.tertiary else MaterialTheme.colorScheme.outline))
                    Text(if (!paired) tx("غير مرتبط", "Not paired") else if (enabled) tx("الوكيل يعمل الآن", "Agent is running") else tx("الوكيل متوقف", "Agent is stopped"), style = MaterialTheme.typography.labelLarge, fontWeight = FontWeight.SemiBold)
                }
                Text(if (!paired) tx("اربط هاتفك بحساب مُمكّن", "Link your phone to your Momken account") else if (enabled) tx("جهازك متصل وجاهز لاستقبال المهام", "Your device is connected and ready for tasks") else tx("جهازك مرتبط، لكن استقبال المهام متوقف", "Your device is paired, but task execution is paused"), style = MaterialTheme.typography.headlineSmall, fontWeight = FontWeight.Bold)
                Text(if (!paired) tx("ابدأ بربط آمن لمرة واحدة. لن تحتاج إلى إدخال كلمة مرور داخل التطبيق.", "Start with a one-time secure pairing. You will not need to enter a password in the app.") else tx("يمكنك تشغيل الوكيل أو إيقافه في أي وقت.", "You can start or stop the agent at any time."), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Button(onClick = if (paired) onStartStop else onPair, enabled = !busy, modifier = Modifier.fillMaxWidth().height(54.dp), shape = CircleShape, colors = ButtonDefaults.buttonColors(containerColor = if (enabled) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.primary)) {
                    if (busy) CircularProgressIndicator(Modifier.size(20.dp), strokeWidth = 2.dp, color = MaterialTheme.colorScheme.onPrimary)
                    else Text(if (!paired) tx("ربط الهاتف", "Link phone") else if (enabled) tx("إيقاف الوكيل", "Stop agent") else tx("تشغيل الوكيل", "Start agent"), fontWeight = FontWeight.Bold)
                }
            }
        }
        Text(tx("مستوى التحكم", "Control mode"), style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            ModeTile(Modifier.weight(1f), tx("قراءة فقط", "Read only"), tx("عرض وفحص الجهاز", "View and inspect the device"), mode == ControlModePolicy.READ_ONLY) { onModeChange(ControlModePolicy.READ_ONLY) }
            ModeTile(Modifier.weight(1f), tx("تحكم كامل", "Full control"), tx("تنفيذ الإجراءات", "Perform actions"), mode == ControlModePolicy.FULL_CONTROL) { onModeChange(ControlModePolicy.FULL_CONTROL) }
        }
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            OutlinedButton(onClick = onOpenPermissions, modifier = Modifier.weight(1f).height(50.dp), shape = CircleShape) { Text(tx("إدارة الصلاحيات", "Manage permissions")) }
            OutlinedButton(onClick = onOpenLogs, modifier = Modifier.weight(1f).height(50.dp), shape = CircleShape) { Text(tx("سجل التشخيص", "Diagnostic logs")) }
        }
        if (message.isNotBlank()) InfoCard(message)
    }
}

@Composable
private fun ModeTile(modifier: Modifier, title: String, description: String, selected: Boolean, onClick: () -> Unit) {
    Card(onClick = onClick, modifier = modifier, shape = RoundedCornerShape(18.dp), border = androidx.compose.foundation.BorderStroke(if (selected) 1.5.dp else 1.dp, if (selected) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.outlineVariant), colors = CardDefaults.cardColors(containerColor = if (selected) MaterialTheme.colorScheme.primaryContainer else MaterialTheme.colorScheme.surface)) {
        Column(Modifier.fillMaxWidth().padding(14.dp), verticalArrangement = Arrangement.spacedBy(5.dp)) {
            Text(if (selected) "●  $title" else title, fontWeight = FontWeight.Bold, style = MaterialTheme.typography.titleSmall)
            Text(description, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}

@Composable
@OptIn(ExperimentalMaterial3Api::class)
private fun PermissionsScreen(modifier: Modifier, onAction: (String) -> Unit, quality: String, onQuality: (String) -> Unit, message: String) {
    ScreenColumn(modifier) {
        ScreenHeading(tx("الصلاحيات", "Permissions"), tx("تحكم بما يمكن للوكيل الوصول إليه على هاتفك", "Choose what the agent can access on your phone"))
        InfoCard(tx("كل صلاحية اختيارية وتُدار من إعدادات Android. فعّل فقط ما تحتاجه للمهام التي تستخدمها.", "Each permission is optional and managed in Android settings. Enable only what your tasks require."))
        if (!BuildConfig.PLAY_DISTRIBUTION) {
            PermissionTile(tx("إمكانية الوصول", "Accessibility"), tx("قراءة عناصر الشاشة والتفاعل معها", "Read screen elements and interact with them"), "accessibility") { onAction("accessibility") }
        }
        PermissionTile(tx("مشاركة الشاشة", "Screen sharing"), tx("إرسال بث الشاشة بعد موافقة Android", "Stream your screen after Android approval"), "screen") { onAction("screen") }
        PermissionTile(tx("العمل بالخلفية", "Background operation"), tx("تقليل قيود توفير البطارية", "Reduce battery restrictions"), "background") { onAction("background") }
        Text(tx("جودة مشاركة الشاشة", "Screen sharing quality"), style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
        SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
            listOf("auto" to tx("تلقائي", "Auto"), "hd" to tx("عالي", "High"), "smooth" to tx("سلس", "Smooth")).forEachIndexed { index, item ->
                SegmentedButton(selected = quality == item.first, onClick = { onQuality(item.first) }, shape = SegmentedButtonDefaults.itemShape(index, 3)) { Text(item.second) }
            }
        }
        if (message.isNotBlank()) InfoCard(message)
    }
}

@Composable
private fun PermissionTile(title: String, description: String, key: String, onClick: () -> Unit) {
    Card(onClick = onClick, shape = RoundedCornerShape(18.dp), border = androidx.compose.foundation.BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant), colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface)) {
        Row(Modifier.fillMaxWidth().padding(16.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Box(Modifier.size(42.dp).clip(RoundedCornerShape(13.dp)).background(MaterialTheme.colorScheme.primaryContainer), contentAlignment = Alignment.Center) {
                Text(when (key) { "accessibility" -> "⌁"; "screen" -> "▣"; "background" -> "◷"; else -> "◇" }, color = MaterialTheme.colorScheme.primary, style = MaterialTheme.typography.titleLarge)
            }
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(3.dp)) {
                Text(title, style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)
                Text(description, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
            Text("›", style = MaterialTheme.typography.headlineSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
    }
}

@Composable
private fun LogsScreen(modifier: Modifier, crashReport: String?, diagnostics: String, onCopy: () -> Unit) {
    ScreenColumn(modifier) {
        ScreenHeading(tx("السجلات والتشخيص", "Logs & diagnostics"), tx("معلومات تساعد على تحليل الأعطال ومشكلات الاتصال", "Information to help diagnose crashes and connection issues"))
        Card(shape = RoundedCornerShape(18.dp), border = androidx.compose.foundation.BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant), colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface)) {
            Column(Modifier.fillMaxWidth().padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(if (crashReport == null) tx("لا يوجد تقرير انهيار محفوظ", "No crash report saved") else tx("تم تسجيل انهيار سابق", "A previous crash was recorded"), fontWeight = FontWeight.Bold, color = if (crashReport == null) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.error)
                Text(crashReport?.takeLast(1800) ?: tx("سيظهر التقرير هنا عند رصد إغلاق غير متوقع.", "A report will appear here if an unexpected shutdown is detected."), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        Text(tx("أحداث التطبيق", "App events"), style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
        Card(shape = RoundedCornerShape(18.dp), border = androidx.compose.foundation.BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant), colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface)) {
            Text(diagnostics.ifBlank { tx("لا توجد أحداث تشخيصية حالياً.", "There are no diagnostic events yet.") }.takeLast(5000), Modifier.fillMaxWidth().padding(16.dp), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        Button(onClick = onCopy, modifier = Modifier.fillMaxWidth().height(52.dp), shape = CircleShape) { Text(tx("نسخ تقرير التشخيص", "Copy diagnostic report")) }
    }
}

@Composable
private fun AccountScreen(modifier: Modifier, paired: Boolean, enabled: Boolean, deviceId: String?, version: String, onDisconnect: () -> Unit) {
    ScreenColumn(modifier) {
        ScreenHeading(tx("الحساب والجهاز", "Account & device"), tx("إدارة ارتباط هذا الهاتف بحساب مُمكّن", "Manage this phone’s connection to your Momken account"))
        Card(shape = RoundedCornerShape(18.dp), border = androidx.compose.foundation.BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant), colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface)) {
            Column(Modifier.fillMaxWidth().padding(18.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Box(Modifier.size(58.dp).clip(CircleShape).background(MaterialTheme.colorScheme.primaryContainer), contentAlignment = Alignment.Center) { Text("M", style = MaterialTheme.typography.headlineMedium, fontWeight = FontWeight.Bold, color = MaterialTheme.colorScheme.primary) }
                Text(if (paired) tx("جهاز مرتبط بحساب مُمكّن", "Device linked to a Momken account") else tx("لا يوجد حساب مرتبط", "No account linked"), style = MaterialTheme.typography.titleMedium, fontWeight = FontWeight.Bold)
                Text(if (paired) tx("تتم المصادقة عبر موافقة حساب مُمكّن. لا تُخزّن كلمة مرور الحساب في هذا التطبيق.", "Authentication uses approval from your Momken account. Your account password is never stored in this app.") else tx("اربط الهاتف من الصفحة الرئيسية لبدء استخدامه.", "Link your phone from the Home screen to get started."), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                AccountValue(tx("معرّف الجهاز", "Device ID"), deviceId ?: "—")
                AccountValue(tx("الحالة", "Status"), if (enabled) tx("متصل ويعمل", "Connected and running") else tx("متوقف", "Stopped"))
                AccountValue(tx("إصدار التطبيق", "App version"), version)
            }
        }
        if (paired) OutlinedButton(onClick = onDisconnect, modifier = Modifier.fillMaxWidth().height(52.dp), shape = CircleShape, colors = ButtonDefaults.outlinedButtonColors(contentColor = MaterialTheme.colorScheme.error)) { Text(tx("فصل هذا الجهاز", "Disconnect this device")) }
        InfoCard(tx("فصل الجهاز يلغي رمز الربط المحلي ويوقف خدمات الوكيل على هذا الهاتف.", "Disconnecting removes the local pairing token and stops agent services on this phone."))
    }
}

@Composable
private fun AccountValue(label: String, value: String) {
    Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
        Text(label, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Text(value, style = MaterialTheme.typography.bodyMedium, fontWeight = FontWeight.Medium)
    }
}

@Composable
private fun SettingsScreen(modifier: Modifier, quality: String, onQuality: (String) -> Unit, themeMode: String, onThemeChange: (String) -> Unit, onLanguage: () -> Unit, version: String) {
    ScreenColumn(modifier) {
        ScreenHeading(tx("الإعدادات", "Settings"), tx("تفضيلات التطبيق وسلوك الوكيل", "App preferences and agent behavior"))
        Card(shape = RoundedCornerShape(18.dp), border = androidx.compose.foundation.BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant), colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface)) {
            Column(Modifier.fillMaxWidth().padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text(tx("المظهر", "Appearance"), style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)
                Text(tx("اختر المظهر المناسب أو اتبع إعدادات الجهاز", "Choose an appearance or follow your device settings"), color = MaterialTheme.colorScheme.onSurfaceVariant, style = MaterialTheme.typography.bodySmall)
                SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
                    listOf(
                        AppThemePolicy.SYSTEM to tx("النظام", "System"),
                        AppThemePolicy.LIGHT to tx("فاتح", "Light"),
                        AppThemePolicy.DARK to tx("داكن", "Dark")
                    ).forEachIndexed { index, item ->
                        SegmentedButton(
                            selected = themeMode == item.first,
                            onClick = { onThemeChange(item.first) },
                            shape = SegmentedButtonDefaults.itemShape(index, 3)
                        ) { Text(item.second, style = MaterialTheme.typography.labelMedium) }
                    }
                }
                HorizontalDivider()
                Text(tx("اللغة", "Language"), style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)
                Text(tx("العربية", "English"), color = MaterialTheme.colorScheme.onSurfaceVariant, style = MaterialTheme.typography.bodySmall)
                OutlinedButton(onClick = onLanguage, modifier = Modifier.fillMaxWidth().height(48.dp), shape = CircleShape) { Text(tx("English", "العربية")) }
                HorizontalDivider()
                Text(tx("جودة مشاركة الشاشة", "Screen sharing quality"), style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)
                listOf("auto" to tx("تلقائي", "Auto"), "hd" to tx("جودة عالية", "High quality"), "smooth" to tx("سلس وتوفير البيانات", "Smooth · data saver")).forEach { item ->
                    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                        RadioButton(selected = quality == item.first, onClick = { onQuality(item.first) })
                        Text(item.second, style = MaterialTheme.typography.bodyMedium)
                    }
                }
            }
        }
        Card(shape = RoundedCornerShape(18.dp), border = androidx.compose.foundation.BorderStroke(1.dp, MaterialTheme.colorScheme.outlineVariant), colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface)) {
            Column(Modifier.fillMaxWidth().padding(16.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                Text(tx("حول التطبيق", "About"), style = MaterialTheme.typography.titleSmall, fontWeight = FontWeight.Bold)
                Text(tx("مُمكّن Phone Agent", "Momken Phone Agent"), fontWeight = FontWeight.Medium)
                Text(tx("الإصدار $version", "Version $version"), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Text(tx("وكيل Android آمن للتحكم المصرّح به وإدارة الجهاز.", "A secure Android agent for authorized control and device management."), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
    }
}

@Composable
private fun InfoCard(text: String) {
    Card(shape = RoundedCornerShape(16.dp), colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.secondaryContainer)) {
        Text(text, Modifier.fillMaxWidth().padding(14.dp), style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSecondaryContainer)
    }
}
