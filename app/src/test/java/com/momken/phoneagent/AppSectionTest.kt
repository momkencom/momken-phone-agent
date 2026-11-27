package com.momken.phoneagent

import org.junit.Assert.assertEquals
import org.junit.Test

class AppSectionTest {
    @Test fun drawerNavigationIndexesResolveToStableSections() {
        assertEquals(AppSection.HOME, AppSection.fromIndex(0))
        assertEquals(AppSection.PERMISSIONS, AppSection.fromIndex(1))
        assertEquals(AppSection.LOGS, AppSection.fromIndex(2))
        assertEquals(AppSection.ACCOUNT, AppSection.fromIndex(3))
        assertEquals(AppSection.SETTINGS, AppSection.fromIndex(4))
    }

    @Test fun invalidNavigationIndexFallsBackToHome() {
        assertEquals(AppSection.HOME, AppSection.fromIndex(-1))
        assertEquals(AppSection.HOME, AppSection.fromIndex(5))
    }
}
