package com.momken.phoneagent

import java.net.URI

/** Allows HTTPS normally and cleartext HTTP only over loopback SSH tunnels. */
object AgentEndpoint {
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
