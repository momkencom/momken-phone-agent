package com.momken.phoneagent

import java.net.URI

data class AgentConnectionSnapshot(
    val enabled: Boolean,
    val hasCredential: Boolean,
    val endpointHost: String?,
    val lastContactAtMillis: Long,
    val lastContactErrorCode: String?,
    val screenStreamState: String,
    val screenStreamErrorCode: String?,
    val screenCaptureActive: Boolean,
) {
    companion object {
        fun create(
            enabled: Boolean,
            hasCredential: Boolean,
            endpoint: String,
            lastContactAtMillis: Long,
            lastContactError: String,
            screenStreamState: String,
            screenStreamError: String,
            screenCaptureActive: Boolean,
        ): AgentConnectionSnapshot {
            val host = runCatching {
                URI(endpoint.trim()).takeIf { it.scheme in setOf("https", "http") }?.host
                    ?.lowercase()?.takeIf { it.matches(Regex("^[a-z0-9.-]{1,253}$")) }
            }.getOrNull()
            fun errorCode(value: String): String? {
                val raw = value.trim().substringBefore(':').take(48)
                return when {
                    raw.matches(Regex("^HTTP [1-5][0-9]{2}$")) -> raw
                    raw.matches(Regex("^[A-Za-z][A-Za-z0-9_]{0,47}$")) -> raw
                    else -> null
                }
            }
            val state = screenStreamState.takeIf { it in setOf("ticket_received", "signaling_connected", "disconnected", "error") } ?: "unconfigured"
            return AgentConnectionSnapshot(
                enabled, hasCredential, host, lastContactAtMillis.coerceAtLeast(0), errorCode(lastContactError),
                state, errorCode(screenStreamError), screenCaptureActive
            )
        }
    }
}
