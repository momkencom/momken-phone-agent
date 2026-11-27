package com.momken.phoneagent

internal enum class AppSection {
    HOME, PERMISSIONS, LOGS, ACCOUNT, SETTINGS;

    companion object {
        fun fromIndex(index: Int): AppSection = entries.getOrNull(index) ?: HOME
    }
}
