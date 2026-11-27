package com.momken.phoneagent

data class DeviceMetricsSnapshot(
    val memoryUsedPercent: Int?,
    val storageUsedPercent: Int?,
    val appPssBytes: Long,
    val batteryPercent: Int?,
    val batteryTemperatureC: Double?,
    val isCharging: Boolean,
) {
    companion object {
        fun create(
            totalMemoryBytes: Long, availableMemoryBytes: Long, appPssBytes: Long,
            totalStorageBytes: Long, availableStorageBytes: Long,
            batteryPercent: Int, batteryTemperatureTenthsC: Int, isCharging: Boolean,
        ): DeviceMetricsSnapshot = DeviceMetricsSnapshot(
            memoryUsedPercent = percent(totalMemoryBytes, availableMemoryBytes),
            storageUsedPercent = percent(totalStorageBytes, availableStorageBytes),
            appPssBytes = appPssBytes.coerceAtLeast(0),
            batteryPercent = batteryPercent.takeIf { it >= 0 }?.coerceIn(0, 100),
            batteryTemperatureC = batteryTemperatureTenthsC.takeIf { it in 0..1000 }?.let { it / 10.0 },
            isCharging = isCharging,
        )

        private fun percent(total: Long, available: Long): Int? {
            if (total <= 0 || available < 0) return null
            return (((total - available.coerceAtMost(total)).toDouble() / total) * 100).toInt().coerceIn(0, 100)
        }
    }
}
