package com.momken.phoneagent

data class AppComponentSnapshot(
    val activities: List<String>, val services: List<String>,
    val receivers: List<String>, val providers: List<String>, val truncated: Boolean
) {
    companion object {
        private const val MAX_ITEMS = 50
        private const val MAX_NAME = 200
        fun create(activities: Array<String>?, services: Array<String>?, receivers: Array<String>?, providers: Array<String>?): AppComponentSnapshot {
            var truncated = false
            fun clean(values: Array<String>?): List<String> {
                val normalized = values.orEmpty().map { it.trim() }.filter { it.isNotBlank() }.distinct()
                if (normalized.size > MAX_ITEMS || normalized.any { it.length > MAX_NAME }) truncated = true
                return normalized.take(MAX_ITEMS).map { it.take(MAX_NAME) }
            }
            return AppComponentSnapshot(clean(activities), clean(services), clean(receivers), clean(providers), truncated)
        }
    }
}
