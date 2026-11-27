package com.momken.phoneagent

import java.net.URI

/** Allows HTTPS normally and cleartext HTTP only over loopback SSH tunnels. */
object AgentEndpoint {
    fun migrateKnownEnvironmentEndpoint(current: String?, configured: String): String {
        return if (current == "https://dev.phone.momken.com" || current == "https://phone.momken.com") configured else current ?: configured
    }

    fun isVerificationUrlAllowed(value: String, baseUrl: String): Boolean = isSameHostHttpsPath(value, baseUrl, "/device/authorize")

    fun isApkUrlAllowed(value: String, baseUrl: String): Boolean {
        return runCatching {
            val uri = URI(value.trim())
            val base = URI(baseUrl.trim())
            uri.scheme.equals("https", ignoreCase = true) && uri.host.equals(base.host, ignoreCase = true) &&
                uri.userInfo == null && uri.path.orEmpty().startsWith("/apks/") && uri.fragment == null
        }.getOrDefault(false)
    }

    private fun isSameHostHttpsPath(value: String, baseUrl: String, path: String): Boolean = runCatching {
        val uri = URI(value.trim())
        val base = URI(baseUrl.trim())
        uri.scheme.equals("https", ignoreCase = true) && uri.host.equals(base.host, ignoreCase = true) &&
            uri.userInfo == null && uri.path == path && uri.fragment == null
    }.getOrDefault(false)

    fun isAllowed(value: String): Boolean {
        return runCatching {
            val uri = URI(value.trim())
            val scheme = uri.scheme?.lowercase()
            val host = uri.host?.lowercase()
            if (host.isNullOrBlank() || uri.userInfo != null || uri.fragment != null) return@runCatching false
            when (scheme) {
                "https" -> true
                "http" -> host == "localhost" || host == "127.0.0.1" || host == "::1"
                else -> false
            }
        }.getOrDefault(false)
    }
}
