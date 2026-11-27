package com.momken.phoneagent

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class AccessibilityDisclosurePolicyTest {
    @Test fun `first accessibility enable requires a separate disclosure`() {
        assertTrue(AccessibilityDisclosurePolicy.shouldShowDisclosure(false))
    }

    @Test fun `previous affirmative consent avoids repeating the disclosure`() {
        assertFalse(AccessibilityDisclosurePolicy.shouldShowDisclosure(true))
    }

    @Test fun `accessibility data access is blocked until affirmative consent`() {
        assertFalse(AccessibilityDisclosurePolicy.isAccessAllowed(false))
        assertTrue(AccessibilityDisclosurePolicy.isAccessAllowed(true))
    }
}
