package com.momken.phoneagent

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class AgentEndpointTest {
    @Test fun switchesOnlyKnownMomkenEndpointWhenChangingBuildEnvironment() {
        assertTrue(AgentEndpoint.migrateKnownEnvironmentEndpoint("https://dev.phone.momken.com", "https://phone.momken.com") == "https://phone.momken.com")
        assertTrue(AgentEndpoint.migrateKnownEnvironmentEndpoint("https://phone.momken.com", "https://dev.phone.momken.com") == "https://dev.phone.momken.com")
        assertTrue(AgentEndpoint.migrateKnownEnvironmentEndpoint("http://127.0.0.1:8765", "https://phone.momken.com") == "http://127.0.0.1:8765")
    }

    @Test fun acceptsHttpsEndpoints() {
        assertTrue(AgentEndpoint.isAllowed("https://agent.example.com"))
        assertTrue(AgentEndpoint.isAllowed("https://phone.momken.com"))
    }

    @Test fun acceptsVerificationUrlOnlyOnConfiguredAgentHost() {
        assertTrue(AgentEndpoint.isVerificationUrlAllowed("https://phone.momken.com/device/authorize", "https://phone.momken.com"))
        assertTrue(AgentEndpoint.isVerificationUrlAllowed("https://dev.phone.momken.com/device/authorize", "https://dev.phone.momken.com"))
        assertFalse(AgentEndpoint.isVerificationUrlAllowed("https://dev.phone.momken.com/device/authorize", "https://phone.momken.com"))
        assertFalse(AgentEndpoint.isVerificationUrlAllowed("https://evil.example/device/authorize", "https://phone.momken.com"))
    }

    @Test fun acceptsApkUrlOnlyOnConfiguredAgentHost() {
        assertTrue(AgentEndpoint.isApkUrlAllowed("https://phone.momken.com/apks/app.apk", "https://phone.momken.com"))
        assertFalse(AgentEndpoint.isApkUrlAllowed("https://dev.phone.momken.com/apks/app.apk", "https://phone.momken.com"))
        assertFalse(AgentEndpoint.isApkUrlAllowed("https://phone.momken.com.evil.example/apks/app.apk", "https://phone.momken.com"))
    }

    @Test fun acceptsHttpOnlyForLoopbackSshTunnels() {
        assertTrue(AgentEndpoint.isAllowed("http://127.0.0.1:8765"))
        assertTrue(AgentEndpoint.isAllowed("http://localhost:8765"))
    }

    @Test fun rejectsCleartextRemoteEndpointsAndOtherSchemes() {
        assertFalse(AgentEndpoint.isAllowed("http://agent.example.com:8765"))
        assertFalse(AgentEndpoint.isAllowed("http://192.168.1.10:8765"))
        assertFalse(AgentEndpoint.isAllowed("ftp://127.0.0.1"))
        assertFalse(AgentEndpoint.isAllowed("not a url"))
    }
}
