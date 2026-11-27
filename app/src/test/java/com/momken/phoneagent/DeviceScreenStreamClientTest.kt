package com.momken.phoneagent

import org.junit.Assert.assertEquals
import org.junit.Assert.assertThrows
import org.junit.Test

class DeviceScreenStreamClientTest {
    @Test fun buildsSecureWebSocketUrlWithEncodedSingleUseCredentials() {
        val url = DeviceScreenStreamClient.signalingUrl(
            "https://dev.phone.momken.com", "session_123456789012345678901234", "ticket_12345678901234567890123456789012"
        )
        assertEquals(
            "wss://dev.phone.momken.com/screenstream/signal?session=session_123456789012345678901234&role=device&ticket=ticket_12345678901234567890123456789012",
            url
        )
    }

    @Test fun convertsLoopbackHttpEndpointToWebSocketOnlyForAllowedEndpoint() {
        assertEquals(
            "ws://127.0.0.1:8765/screenstream/signal?session=session_123456789012345678901234&role=device&ticket=ticket_12345678901234567890123456789012",
            DeviceScreenStreamClient.signalingUrl("http://127.0.0.1:8765", "session_123456789012345678901234", "ticket_12345678901234567890123456789012")
        )
    }

    @Test fun parsesSessionTicketAndShortLivedTurnCredentials() {
        val ticket = DeviceScreenStreamClient.parseTicketPayload(
            """{"sessionId":"session_123456789012345678901234","deviceTicket":"ticket_12345678901234567890123456789012","iceServers":[{"urls":["turn:turn.momken.com:3478?transport=udp","turns:turn.momken.com:5349?transport=tcp"],"username":"1800003600:session","credential":"signed-value"}]}"""
        )
        assertEquals(2, ticket.iceServers.single().urls.size)
        assertEquals("1800003600:session", ticket.iceServers.single().username)
        assertEquals("signed-value", ticket.iceServers.single().credential)
    }

    @Test fun acceptsOlderSessionTicketWithoutTurnServers() {
        val ticket = DeviceScreenStreamClient.parseTicketPayload(
            """{"sessionId":"session_123456789012345678901234","deviceTicket":"ticket_12345678901234567890123456789012"}"""
        )
        assertEquals(emptyList<ScreenIceServer>(), ticket.iceServers)
    }

    @Test fun rejectsInvalidSessionCredentials() {
        assertThrows(IllegalArgumentException::class.java) {
            ScreenSessionTicket("", "device_ticket_value_12345678901234567890")
        }
        assertThrows(IllegalArgumentException::class.java) {
            ScreenSessionTicket("session_123456789012345678901234", "short")
        }
    }
    @Test fun closeAsyncRunsConnectionPoolCleanupOffCallingThread() {
        val client = DeviceScreenStreamClient()
        val callerThread = Thread.currentThread()
        val completed = java.util.concurrent.CountDownLatch(1)
        var cleanupThread: Thread? = null

        client.closeAsync {
            cleanupThread = Thread.currentThread()
            completed.countDown()
        }

        org.junit.Assert.assertTrue("cleanup should complete", completed.await(5, java.util.concurrent.TimeUnit.SECONDS))
        org.junit.Assert.assertNotNull(cleanupThread)
        org.junit.Assert.assertNotSame("network cleanup must not run on caller/main thread", callerThread, cleanupThread)
    }

}
