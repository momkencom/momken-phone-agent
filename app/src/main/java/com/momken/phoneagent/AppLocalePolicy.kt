package com.momken.phoneagent

internal object AppLocalePolicy {
    fun text(language: String, arabic: String, english: String): String =
        if (language == "ar") arabic else english

    fun isRtl(language: String): Boolean = language == "ar"

    fun initialLanguage(systemLanguage: String): String =
        if (systemLanguage == "ar" || systemLanguage == "en") systemLanguage else "ar"
}
