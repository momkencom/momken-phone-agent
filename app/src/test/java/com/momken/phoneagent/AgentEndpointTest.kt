package com.momken.phoneagent

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class AgentEndpointTest {
    @Test fun acceptsHttpsEndpoints() {
        assertTrue(AgentEndpoint.isAllowed("https://agent.example.com"))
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
