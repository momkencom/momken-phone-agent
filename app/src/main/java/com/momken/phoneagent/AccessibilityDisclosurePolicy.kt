package com.momken.phoneagent

/** Google Play requires a separate, affirmative in-app disclosure before enabling Accessibility access. */
internal object AccessibilityDisclosurePolicy {
    fun shouldShowDisclosure(consentRecorded: Boolean): Boolean = !consentRecorded

    fun isAccessAllowed(consentRecorded: Boolean): Boolean = consentRecorded
}
