package com.momken.phoneagent

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class AgentProcessSnapshotTest {
    @Test fun reportsOnlyBoundedNonNegativeCurrentProcessMeasurements() {
        val value = AgentProcessSnapshot.create(
            processId = 1234,
            processUid = 10234,
            processCpuTimeMillis = 456,
            pssBytes = 2_048_000,
            javaHeapAllocatedBytes = 1_000,
            javaHeapFreeBytes = 500,
            javaHeapMaxBytes = 4_000,
            nativeHeapAllocatedBytes = 2_000,
            nativeHeapSizeBytes = 3_000,
            nativeHeapFreeBytes = 1_000,
            threadCount = 8,
        )

        assertEquals(1234, value.processId)
        assertEquals(10234, value.processUid)
        assertEquals(456L, value.processCpuTimeMillis)
        assertEquals(2_048_000L, value.pssBytes)
        assertEquals(1_000L, value.javaHeapAllocatedBytes)
        assertEquals(8, value.threadCount)
    }

    @Test fun clampsInvalidProcessMeasurementsToSafeNonNegativeValues() {
        val value = AgentProcessSnapshot.create(-1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1)

        assertEquals(0, value.processId)
        assertEquals(0, value.processUid)
        assertEquals(0L, value.processCpuTimeMillis)
        assertEquals(0L, value.pssBytes)
        assertEquals(0L, value.javaHeapAllocatedBytes)
        assertEquals(0L, value.javaHeapFreeBytes)
        assertEquals(0L, value.javaHeapMaxBytes)
        assertEquals(0L, value.nativeHeapAllocatedBytes)
        assertEquals(0L, value.nativeHeapSizeBytes)
        assertEquals(0L, value.nativeHeapFreeBytes)
        assertEquals(0, value.threadCount)
    }

    @Test fun doesNotReportMoreFreeJavaHeapThanTheMaximumHeap() {
        val value = AgentProcessSnapshot.create(1, 1, 1, 1, 900, 900, 100, 1, 1, 1, 1)
        assertTrue(value.javaHeapFreeBytes <= value.javaHeapMaxBytes)
        assertTrue(value.javaHeapAllocatedBytes <= value.javaHeapMaxBytes)
        assertTrue(value.nativeHeapAllocatedBytes <= value.nativeHeapSizeBytes)
        assertTrue(value.nativeHeapFreeBytes <= value.nativeHeapSizeBytes)
    }
}
