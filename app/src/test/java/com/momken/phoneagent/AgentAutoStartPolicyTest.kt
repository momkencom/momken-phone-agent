package com.momken.phoneagent

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class AgentAutoStartPolicyTest {
    @Test fun `starts after app update when a valid device pairing is saved`() {
        assertTrue(AgentAutoStartPolicy.shouldStart("android.intent.action.MY_PACKAGE_REPLACED", "https://dev.phone.momken.com", "a".repeat(64)))
    }

    @Test fun `starts after reboot when a valid device pairing is saved`() {
        assertTrue(AgentAutoStartPolicy.shouldStart("android.intent.action.BOOT_COMPLETED", "https://dev.phone.momken.com", "a".repeat(64)))
    }

    @Test fun `does not start when no device token is saved`() {
        assertFalse(AgentAutoStartPolicy.shouldStart("android.intent.action.MY_PACKAGE_REPLACED", "https://dev.phone.momken.com", ""))
    }

    @Test fun `does not start for an unsupported broadcast`() {
        assertFalse(AgentAutoStartPolicy.shouldStart("android.intent.action.SCREEN_OFF", "https://dev.phone.momken.com", "a".repeat(64)))
    }

    @Test fun `does not start for an invalid endpoint`() {
        assertFalse(AgentAutoStartPolicy.shouldStart("android.intent.action.BOOT_COMPLETED", "http://example.com", "a".repeat(64)))
    }
}
