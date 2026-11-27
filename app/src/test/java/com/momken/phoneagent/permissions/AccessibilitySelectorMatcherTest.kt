package com.momken.phoneagent.permissions

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class AccessibilitySelectorMatcherTest {
    @Test fun textSelectorMatchesVisibleContentDescriptionWhenTextIsEmpty() {
        assertTrue(AccessibilitySelectorMatcher.matches("text", "", "البحث باستخدام الذكاء الاصطناعي", "", "البحث باستخدام الذكاء الاصطناعي"))
    }
    @Test fun textSelectorStillMatchesNodeText() {
        assertTrue(AccessibilitySelectorMatcher.matches("text", "Search", "", "", "search"))
    }
    @Test fun descriptionSelectorDoesNotMatchNodeText() {
        assertFalse(AccessibilitySelectorMatcher.matches("description", "Search", "", "", "search"))
    }
    @Test fun viewIdSelectorRequiresExactResourceId() {
        assertTrue(AccessibilitySelectorMatcher.matches("view_id", "", "", "com.android.chrome:id/url_bar", "com.android.chrome:id/url_bar"))
        assertFalse(AccessibilitySelectorMatcher.matches("view_id", "", "", "other", "com.android.chrome:id/url_bar"))
    }
}
