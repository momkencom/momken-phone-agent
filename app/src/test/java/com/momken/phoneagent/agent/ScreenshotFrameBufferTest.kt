package com.momken.phoneagent.agent

import org.junit.Assert.assertArrayEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertNotNull
import org.junit.Test

class ScreenshotFrameBufferTest {
    @Test fun returnsNullUntilAFrameArrives() {
        val buffer = ScreenshotFrameBuffer(1)
        assertNull(buffer.await())
    }

    @Test fun returnsTheLatestPublishedFrame() {
        val buffer = ScreenshotFrameBuffer(100)
        val frame = byteArrayOf(1, 2, 3)
        buffer.publish(frame)
        assertArrayEquals(frame, buffer.await())
    }

    @Test fun doesNotExposeItsInternalFrameArray() {
        val buffer = ScreenshotFrameBuffer(100)
        val frame = byteArrayOf(1, 2, 3)
        buffer.publish(frame)
        frame[0] = 9
        val result = buffer.await()!!
        assertArrayEquals(byteArrayOf(1, 2, 3), result)
        result[1] = 9
        assertArrayEquals(byteArrayOf(1, 2, 3), buffer.await())
    }
}
