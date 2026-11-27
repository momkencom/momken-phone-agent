package com.momken.phoneagent

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.unit.sp

/** FinanceTik visual language adapted for the Momken Phone Agent product. */
internal object MomkenDesignTokens {
    const val LightBackground = 0xFFF7F7F5
    const val LightSurface = 0xFFFFFFFF
    const val LightSurfaceAlt = 0xFFF0F0ED
    const val LightText = 0xFF171717
    const val LightMuted = 0xFF666662
    const val LightBorder = 0xFFE5E5E1
    const val LightAccent = 0xFFA8D8C3

    const val DarkBackground = 0xFF111211
    const val DarkSurface = 0xFF1A1B19
    const val DarkSurfaceAlt = 0xFF242522
    const val DarkText = 0xFFF2F2EE
    const val DarkMuted = 0xFFAAA9A2
    const val DarkBorder = 0xFF343530
    const val DarkAccent = 0xFFB7E4CE

    const val Error = 0xFFB42318
    const val DarkError = 0xFFFF6568
}

private val financeTikLight = lightColorScheme(
    primary = Color(MomkenDesignTokens.LightText),
    onPrimary = Color(MomkenDesignTokens.LightBackground),
    primaryContainer = Color(MomkenDesignTokens.LightAccent),
    onPrimaryContainer = Color(MomkenDesignTokens.LightText),
    secondary = Color(MomkenDesignTokens.LightMuted),
    onSecondary = Color.White,
    secondaryContainer = Color(MomkenDesignTokens.LightSurfaceAlt),
    onSecondaryContainer = Color(MomkenDesignTokens.LightText),
    tertiary = Color(0xFF80B99D),
    background = Color(MomkenDesignTokens.LightBackground),
    surface = Color(MomkenDesignTokens.LightSurface),
    surfaceVariant = Color(MomkenDesignTokens.LightSurfaceAlt),
    onSurface = Color(MomkenDesignTokens.LightText),
    onSurfaceVariant = Color(MomkenDesignTokens.LightMuted),
    outline = Color(0xFFB8B8B1),
    outlineVariant = Color(MomkenDesignTokens.LightBorder),
    error = Color(MomkenDesignTokens.Error),
    onError = Color.White,
    errorContainer = Color(0xFFFEE4E2),
    onErrorContainer = Color(0xFF7A271A),
    surfaceTint = Color(MomkenDesignTokens.LightText)
)

private val financeTikDark = darkColorScheme(
    primary = Color(MomkenDesignTokens.DarkText),
    onPrimary = Color(MomkenDesignTokens.DarkBackground),
    primaryContainer = Color(MomkenDesignTokens.DarkAccent),
    onPrimaryContainer = Color(MomkenDesignTokens.LightText),
    secondary = Color(MomkenDesignTokens.DarkMuted),
    onSecondary = Color(MomkenDesignTokens.LightText),
    secondaryContainer = Color(MomkenDesignTokens.DarkSurfaceAlt),
    onSecondaryContainer = Color(MomkenDesignTokens.DarkText),
    tertiary = Color(MomkenDesignTokens.DarkAccent),
    background = Color(MomkenDesignTokens.DarkBackground),
    surface = Color(MomkenDesignTokens.DarkSurface),
    surfaceVariant = Color(MomkenDesignTokens.DarkSurfaceAlt),
    onSurface = Color(MomkenDesignTokens.DarkText),
    onSurfaceVariant = Color(MomkenDesignTokens.DarkMuted),
    outline = Color(0xFF555650),
    outlineVariant = Color(MomkenDesignTokens.DarkBorder),
    error = Color(MomkenDesignTokens.DarkError),
    onError = Color(0xFF321010),
    errorContainer = Color(0xFF5A1F20),
    onErrorContainer = Color(0xFFFFDAD6),
    surfaceTint = Color(MomkenDesignTokens.DarkText)
)

private val arabicFont = FontFamily(
    Font(R.font.ibm_plex_sans_arabic_regular, FontWeight.Normal),
    Font(R.font.ibm_plex_sans_arabic_medium, FontWeight.Medium),
    Font(R.font.ibm_plex_sans_arabic_semibold, FontWeight.SemiBold)
)

private fun financeTikTypography(fontFamily: FontFamily): Typography {
    val base = Typography()
    fun TextStyle.withBrandFont() = copy(fontFamily = fontFamily, letterSpacing = 0.sp)
    return Typography(
        displayLarge = base.displayLarge.withBrandFont(),
        displayMedium = base.displayMedium.withBrandFont(),
        displaySmall = base.displaySmall.withBrandFont(),
        headlineLarge = base.headlineLarge.withBrandFont(),
        headlineMedium = base.headlineMedium.withBrandFont(),
        headlineSmall = base.headlineSmall.withBrandFont(),
        titleLarge = base.titleLarge.withBrandFont(),
        titleMedium = base.titleMedium.withBrandFont(),
        titleSmall = base.titleSmall.withBrandFont(),
        bodyLarge = base.bodyLarge.withBrandFont(),
        bodyMedium = base.bodyMedium.withBrandFont(),
        bodySmall = base.bodySmall.withBrandFont(),
        labelLarge = base.labelLarge.withBrandFont(),
        labelMedium = base.labelMedium.withBrandFont(),
        labelSmall = base.labelSmall.withBrandFont()
    )
}

@Composable
internal fun MomkenPhoneAgentTheme(themeMode: String, content: @Composable () -> Unit) {
    val dark = AppThemePolicy.isDark(themeMode, isSystemInDarkTheme())
    val language = LocalConfiguration.current.locales[0].language
    MaterialTheme(
        colorScheme = if (dark) financeTikDark else financeTikLight,
        typography = financeTikTypography(arabicFont),
        content = content
    )
}
