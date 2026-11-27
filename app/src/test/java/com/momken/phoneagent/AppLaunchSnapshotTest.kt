package com.momken.phoneagent

import org.junit.Assert.*
import org.junit.Test

class AppLaunchSnapshotTest {
    @Test fun reportsLaunchableIntentAndBoundedCategories() {
        val result = AppLaunchSnapshot.create("android.intent.action.MAIN", "sample/.MainActivity", arrayOf("LAUNCHER", "LAUNCHER", ""))
        assertTrue(result.launchable)
        assertEquals("android.intent.action.MAIN", result.action)
        assertEquals("sample/.MainActivity", result.component)
        assertEquals(listOf("LAUNCHER"), result.categories)
    }
    @Test fun reportsMissingLaunchIntent() {
        val result = AppLaunchSnapshot.create(null, null, null)
        assertFalse(result.launchable)
        assertTrue(result.categories.isEmpty())
    }
}
