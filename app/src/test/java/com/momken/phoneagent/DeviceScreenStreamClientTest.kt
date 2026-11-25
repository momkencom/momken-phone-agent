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

    @Test fun rejectsInvalidSessionCredentials() {
        assertThrows(IllegalArgumentException::class.java) {
            ScreenSessionTicket("", "device_ticket_value_12345678901234567890")
        }
        assertThrows(IllegalArgumentException::class.java) {
            ScreenSessionTicket("session_123456789012345678901234", "short")
        }
    }
}
