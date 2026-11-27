package com.momken.phoneagent

import org.junit.Assert.*
import org.junit.Test

class AppBuildSnapshotTest {
    @Test fun selectsSigningApiAtAndroidP() {
        assertFalse(AppBuildSnapshot.usesModernSigningInfo(27))
        assertTrue(AppBuildSnapshot.usesModernSigningInfo(28))
        assertTrue(AppBuildSnapshot.usesModernSigningInfo(35))
    }

    @Test fun returnsSdkFlagsAndSigningDigests() {
        val result = AppBuildSnapshot.create(35, 23, true, false, true, false, arrayOf("AA:BB", "CC:DD"))
        assertEquals(35, result.targetSdk)
        assertEquals(23, result.minSdk)
        assertTrue(result.debuggable)
        assertFalse(result.testOnly)
        assertTrue(result.allowBackup)
        assertFalse(result.usesCleartextTraffic)
        assertEquals(listOf("AA:BB", "CC:DD"), result.signingSha256)
        assertFalse(result.truncated)
    }

    @Test fun boundsAndNormalizesSigningDigests() {
        val digests = Array(10) { "aa:bb:" + "cc:".repeat(30) }
        val result = AppBuildSnapshot.create(35, 23, false, false, false, false, digests)
        assertEquals(5, result.signingSha256.size)
        assertTrue(result.truncated)
        assertTrue(result.signingSha256.all { it.length <= 96 && it == it.uppercase() })
    }

    @Test fun handlesMissingSigningCertificates() {
        val result = AppBuildSnapshot.create(0, 0, false, false, false, false, null)
        assertTrue(result.signingSha256.isEmpty())
        assertFalse(result.truncated)
    }
}
