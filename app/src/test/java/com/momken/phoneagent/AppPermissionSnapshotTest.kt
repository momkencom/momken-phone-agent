package com.momken.phoneagent

import org.junit.Assert.*
import org.junit.Test

class AppPermissionSnapshotTest {
    @Test fun mapsGrantedAndDeniedPermissions() {
        val result = AppPermissionSnapshot.create(arrayOf("android.permission.CAMERA", "android.permission.RECORD_AUDIO"), intArrayOf(0x2, 0))
        assertEquals(2, result.entries.size)
        assertTrue(result.entries[0].granted)
        assertFalse(result.entries[1].granted)
        assertFalse(result.truncated)
    }

    @Test fun missingFlagsAreDeniedAndNullArraysAreEmpty() {
        val result = AppPermissionSnapshot.create(arrayOf("permission.ONE"), null)
        assertFalse(result.entries.single().granted)
        assertTrue(AppPermissionSnapshot.create(null, null).entries.isEmpty())
    }

    @Test fun boundsPermissionCountAndNameLength() {
        val names = Array(120) { "p".repeat(250) }
        val result = AppPermissionSnapshot.create(names, IntArray(120) { 0x2 })
        assertEquals(100, result.entries.size)
        assertEquals(200, result.entries.first().name.length)
        assertTrue(result.truncated)
    }
}
