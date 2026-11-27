package com.momken.phoneagent

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class DeviceMetricsSnapshotTest {
    @Test fun reportsBoundedPercentagesAndNonNegativeByteCounts() {
        val value = DeviceMetricsSnapshot.create(
            totalMemoryBytes = 8_000L, availableMemoryBytes = 2_000L,
            appPssBytes = 1_500L, totalStorageBytes = 20_000L, availableStorageBytes = 5_000L,
            batteryPercent = 140, batteryTemperatureTenthsC = 421, isCharging = true
        )
        assertEquals(75, value.memoryUsedPercent)
        assertEquals(75, value.storageUsedPercent)
        assertEquals(100, value.batteryPercent)
        assertEquals(42.1, value.batteryTemperatureC!!, 0.001)
        assertEquals(1_500L, value.appPssBytes)
    }

    @Test fun safelyHandlesMissingOrInvalidMeasurements() {
        val value = DeviceMetricsSnapshot.create(-1, -1, -1, 0, -1, -1, -1, false)
        assertNull(value.memoryUsedPercent)
        assertNull(value.storageUsedPercent)
        assertNull(value.batteryPercent)
        assertNull(value.batteryTemperatureC)
        assertEquals(0L, value.appPssBytes)
    }
}
