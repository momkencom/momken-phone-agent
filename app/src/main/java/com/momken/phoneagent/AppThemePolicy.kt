package com.momken.phoneagent

/** Stable theme preference values stored in the app's private preferences. */
internal object AppThemePolicy {
    const val SYSTEM = "system"
    const val LIGHT = "light"
    const val DARK = "dark"

    fun normalize(value: String?): String = when (value) {
        LIGHT -> LIGHT
        DARK -> DARK
        else -> SYSTEM
    }

    fun isDark(preference: String?, systemDark: Boolean): Boolean = when (normalize(preference)) {
        LIGHT -> false
        DARK -> true
        else -> systemDark
    }
}
