package com.momken.phoneagent.agent

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class AppStateAssertionTest {
    @Test fun passesWhenExpectedPackageIsForeground() {
        val result = AppStateAssertion.evaluate("com.example.demo", true, true, "com.example.demo")
        assertTrue(result.passed)
    }

    @Test fun failsWhenAnotherPackageIsForeground() {
        val result = AppStateAssertion.evaluate("com.android.settings", true, true, "com.example.demo")
        assertFalse(result.passed)
    }

    @Test fun checksOptionalInteractiveAndAccessibilityExpectations() {
        assertFalse(AppStateAssertion.evaluate("com.example.demo", false, true, "com.example.demo", expectedInteractive = true).passed)
        assertFalse(AppStateAssertion.evaluate("com.example.demo", true, false, "com.example.demo", expectedAccessibilityConnected = true).passed)
    }

    @Test fun rejectsBlankExpectedPackage() {
        try {
            AppStateAssertion.evaluate("com.example.demo", true, true, "  ")
            throw AssertionError("blank package should be rejected")
        } catch (_: IllegalArgumentException) { }
    }
}
