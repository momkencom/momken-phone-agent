package com.momken.phoneagent

import org.junit.Assert.*
import org.junit.Test

class AppComponentSnapshotTest {
    @Test fun returnsBoundedComponentGroups() {
        val result = AppComponentSnapshot.create(arrayOf("A", "B"), arrayOf("S"), null, arrayOf("P"))
        assertEquals(listOf("A", "B"), result.activities)
        assertEquals(listOf("S"), result.services)
        assertTrue(result.receivers.isEmpty())
        assertEquals(listOf("P"), result.providers)
        assertFalse(result.truncated)
    }
    @Test fun capsEachGroupAndTrimsLongNames() {
        val names = Array(60) { index -> "$index-" + "x".repeat(260) }
        val result = AppComponentSnapshot.create(names, names, names, names)
        assertEquals(50, result.activities.size)
        assertEquals(200, result.activities.first().length)
        assertTrue(result.truncated)
    }
    @Test fun removesBlankAndDuplicateNames() {
        val result = AppComponentSnapshot.create(arrayOf("A", "", "A", " B "), null, null, null)
        assertEquals(listOf("A", "B"), result.activities)
    }
}
