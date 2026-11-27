package com.momken.phoneagent

import org.junit.Assert.assertEquals
import org.junit.Test

class AppThemePolicyTest {
    @Test fun missingOrUnknownPreferenceFollowsSystemTheme() {
        assertEquals(AppThemePolicy.SYSTEM, AppThemePolicy.normalize(null))
        assertEquals(AppThemePolicy.SYSTEM, AppThemePolicy.normalize("automatic"))
    }

    @Test fun explicitLightAndDarkPreferencesArePreserved() {
        assertEquals(AppThemePolicy.LIGHT, AppThemePolicy.normalize("light"))
        assertEquals(AppThemePolicy.DARK, AppThemePolicy.normalize("dark"))
    }

    @Test fun resolvesSystemAndExplicitThemeChoices() {
        assertEquals(false, AppThemePolicy.isDark(AppThemePolicy.SYSTEM, systemDark = false))
        assertEquals(true, AppThemePolicy.isDark(AppThemePolicy.SYSTEM, systemDark = true))
        assertEquals(false, AppThemePolicy.isDark(AppThemePolicy.LIGHT, systemDark = true))
        assertEquals(true, AppThemePolicy.isDark(AppThemePolicy.DARK, systemDark = false))
    }
}
