package com.momken.phoneagent.agent

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class ScreenCaptureProfileTest {
    @Test fun `quality names map to bounded profiles`() {
        assertEquals(ScreenCaptureProfile.Mode.AUTO, ScreenCaptureProfile.from("unknown").mode)
        assertEquals(ScreenCaptureProfile.Mode.HD, ScreenCaptureProfile.from("hd").mode)
        assertEquals(ScreenCaptureProfile.Mode.SMOOTH, ScreenCaptureProfile.from("smooth").mode)
        assertEquals(30, ScreenCaptureProfile.from("hd").maxFps)
        assertTrue(ScreenCaptureProfile.from("smooth").jpegQuality < ScreenCaptureProfile.from("hd").jpegQuality)
    }

    @Test fun `dimensions preserve aspect ratio and never upscale`() {
        val hd = ScreenCaptureProfile.from("hd").dimensions(1080, 2400)
        assertEquals(864, hd.first)
        assertEquals(1920, hd.second)
        val smooth = ScreenCaptureProfile.from("smooth").dimensions(1080, 2400)
        assertEquals(432, smooth.first)
        assertEquals(960, smooth.second)
        assertEquals(540, ScreenCaptureProfile.from("hd").dimensions(540, 960).first)
    }

    @Test fun `frame limiter caps capture to thirty frames per second`() {
        val profile = ScreenCaptureProfile.from("auto")
        assertTrue(profile.shouldCapture(1_000_000_000, 0))
        assertTrue(!profile.shouldCapture(1_033_000_000, 1_000_000_000))
        assertTrue(profile.shouldCapture(1_034_000_000, 1_000_000_000))
    }
}
