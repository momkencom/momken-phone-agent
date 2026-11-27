package com.momken.phoneagent

/** Bounded, app-owned diagnostics only; never reads Android-wide logs or other apps' data. */
data class AgentDiagnosticsSnapshot(
    val capturedAtMillis: Long,
    val hasCrashReport: Boolean,
    val crashReport: String,
    val recentEvents: String,
) {
    companion object {
        const val MAX_SECTION_CHARS = 12_000

        fun create(crashReport: String?, events: String, capturedAtMillis: Long): AgentDiagnosticsSnapshot =
            AgentDiagnosticsSnapshot(
                capturedAtMillis = capturedAtMillis,
                hasCrashReport = !crashReport.isNullOrBlank(),
                crashReport = crashReport.orEmpty().takeLast(MAX_SECTION_CHARS),
                recentEvents = events.takeLast(MAX_SECTION_CHARS),
            )
    }
}
