package com.momken.phoneagent

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class AppLocalePolicyTest {
    @Test fun `Arabic selects Arabic text and RTL`() {
        assertEquals("الرئيسية", AppLocalePolicy.text("ar", "الرئيسية", "Home"))
        assertTrue(AppLocalePolicy.isRtl("ar"))
    }

    @Test fun `English selects English text and LTR`() {
        assertEquals("Home", AppLocalePolicy.text("en", "الرئيسية", "Home"))
        assertFalse(AppLocalePolicy.isRtl("en"))
    }

    @Test fun `initial language follows supported device language`() {
        assertEquals("ar", AppLocalePolicy.initialLanguage("ar"))
        assertEquals("en", AppLocalePolicy.initialLanguage("en"))
    }

    @Test fun `unsupported device language defaults to Arabic`() {
        assertEquals("ar", AppLocalePolicy.initialLanguage("fr"))
    }

    @Test fun `unknown language safely falls back to English`() {
        assertEquals("Home", AppLocalePolicy.text("fr", "الرئيسية", "Home"))
        assertFalse(AppLocalePolicy.isRtl("fr"))
    }
}
