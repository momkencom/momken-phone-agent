package com.momken.phoneagent

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class NetworkStatusSnapshotTest {
    @Test fun reportsBoundedConnectivityCapabilities() {
        val snapshot = NetworkStatusSnapshot.create(true, true, true, false, listOf("wifi", "vpn"))
        assertTrue(snapshot.hasActiveNetwork)
        assertTrue(snapshot.hasInternetCapability)
        assertTrue(snapshot.isValidated)
        assertFalse(snapshot.isMetered)
        assertEquals(listOf("wifi", "vpn"), snapshot.transports)
    }

    @Test fun removesNetworkClaimsWhenNoActiveNetworkExists() {
        val snapshot = NetworkStatusSnapshot.create(false, true, true, true, listOf("wifi", "unknown"))
        assertFalse(snapshot.hasInternetCapability)
        assertFalse(snapshot.isValidated)
        assertFalse(snapshot.isMetered)
        assertEquals(emptyList<String>(), snapshot.transports)
    }
}
