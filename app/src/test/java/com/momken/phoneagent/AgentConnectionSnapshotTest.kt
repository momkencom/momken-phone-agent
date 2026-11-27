package com.momken.phoneagent

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Assert.assertNull
import org.junit.Test

class AgentConnectionSnapshotTest {
    @Test fun exposesOnlyEndpointHostAndErrorCodeNotSecretsOrPaths() {
        val snapshot = AgentConnectionSnapshot.create(
            enabled = true,
            hasCredential = true,
            endpoint = "https://user:password@example.com/private/path?token=secret",
            lastContactAtMillis = 1234,
            lastContactError = "IOException: failed for https://example.com/private?token=secret",
            screenStreamState = "error",
            screenStreamError = "SocketException: secret detail",
            screenCaptureActive = false,
        )
        assertEquals("example.com", snapshot.endpointHost)
        assertEquals("IOException", snapshot.lastContactErrorCode)
        assertEquals("SocketException", snapshot.screenStreamErrorCode)
        assertTrue(snapshot.hasCredential)
    }

    @Test fun invalidEndpointDoesNotLeakRawValue() {
        val snapshot = AgentConnectionSnapshot.create(false, false, "not-a-url?token=secret", 0, "", "", "", false)
        assertNull(snapshot.endpointHost)
        assertEquals("unconfigured", snapshot.screenStreamState)
    }
}
