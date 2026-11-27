package com.momken.phoneagent.agent

/** A bounded, read-only assertion over the foreground app and basic device readiness. */
internal data class AppStateAssertionResult(
    val passed: Boolean,
    val expectedPackage: String,
    val actualPackage: String?,
    val screenInteractive: Boolean,
    val accessibilityConnected: Boolean,
)

internal object AppStateAssertion {
    fun evaluate(
        actualPackage: String?,
        actualInteractive: Boolean,
        actualAccessibilityConnected: Boolean,
        expectedPackage: String,
        expectedInteractive: Boolean? = null,
        expectedAccessibilityConnected: Boolean? = null,
    ): AppStateAssertionResult {
        require(expectedPackage.isNotBlank()) { "expectedPackage is required" }
        val passed = actualPackage == expectedPackage &&
            (expectedInteractive == null || actualInteractive == expectedInteractive) &&
            (expectedAccessibilityConnected == null || actualAccessibilityConnected == expectedAccessibilityConnected)
        return AppStateAssertionResult(
            passed = passed,
            expectedPackage = expectedPackage,
            actualPackage = actualPackage,
            screenInteractive = actualInteractive,
            accessibilityConnected = actualAccessibilityConnected,
        )
    }
}
