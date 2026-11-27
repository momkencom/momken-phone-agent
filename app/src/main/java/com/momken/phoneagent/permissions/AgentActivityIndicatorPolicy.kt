package com.momken.phoneagent.permissions

internal object AgentActivityIndicatorPolicy {
    const val MINIMUM_VISIBLE_DURATION_MS = 1000L

    fun clearDelayMs(shownAtMs: Long, nowMs: Long): Long {
        val elapsed = (nowMs - shownAtMs).coerceAtLeast(0L)
        return (MINIMUM_VISIBLE_DURATION_MS - elapsed).coerceAtLeast(0L)
    }
}
