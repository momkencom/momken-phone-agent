package com.momken.phoneagent

data class AppBuildSnapshot(
    val targetSdk: Int,
    val minSdk: Int,
    val debuggable: Boolean,
    val testOnly: Boolean,
    val allowBackup: Boolean,
    val usesCleartextTraffic: Boolean,
    val signingSha256: List<String>,
    val truncated: Boolean
) {
    companion object {
        fun usesModernSigningInfo(sdkInt: Int): Boolean = sdkInt >= 28

        private const val MAX_CERTIFICATES = 5
        private const val MAX_DIGEST_LENGTH = 96

        fun create(
            targetSdk: Int, minSdk: Int, debuggable: Boolean, testOnly: Boolean,
            allowBackup: Boolean, usesCleartextTraffic: Boolean, signingSha256: Array<String>?
        ): AppBuildSnapshot {
            var truncated = false
            val raw = signingSha256.orEmpty().map { it.trim().uppercase() }.filter { it.isNotBlank() }
            if (raw.size > MAX_CERTIFICATES || raw.any { it.length > MAX_DIGEST_LENGTH }) truncated = true
            val digests = raw.take(MAX_CERTIFICATES).map { it.take(MAX_DIGEST_LENGTH) }
            return AppBuildSnapshot(targetSdk.coerceAtLeast(0), minSdk.coerceAtLeast(0), debuggable,
                testOnly, allowBackup, usesCleartextTraffic, digests, truncated)
        }
    }
}
