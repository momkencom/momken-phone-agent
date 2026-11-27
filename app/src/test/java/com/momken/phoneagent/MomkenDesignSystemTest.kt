package com.momken.phoneagent

import org.junit.Assert.assertEquals
import org.junit.Test

class MomkenDesignSystemTest {
    @Test fun lightPaletteMatchesFinanceTikBrandTokens() {
        assertEquals(0xFFF7F7F5, MomkenDesignTokens.LightBackground)
        assertEquals(0xFFFFFFFF, MomkenDesignTokens.LightSurface)
        assertEquals(0xFF171717, MomkenDesignTokens.LightText)
        assertEquals(0xFFA8D8C3, MomkenDesignTokens.LightAccent)
        assertEquals(0xFFE5E5E1, MomkenDesignTokens.LightBorder)
    }

    @Test fun darkPaletteMatchesFinanceTikBrandTokens() {
        assertEquals(0xFF111211, MomkenDesignTokens.DarkBackground)
        assertEquals(0xFF1A1B19, MomkenDesignTokens.DarkSurface)
        assertEquals(0xFFF2F2EE, MomkenDesignTokens.DarkText)
        assertEquals(0xFFB7E4CE, MomkenDesignTokens.DarkAccent)
        assertEquals(0xFF343530, MomkenDesignTokens.DarkBorder)
    }
}
