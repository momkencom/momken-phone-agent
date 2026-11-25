package com.momken.phoneagent.agent

import java.util.concurrent.CountDownLatch
import java.util.concurrent.TimeUnit

/**
 * Thread-safe handoff of the newest encoded screenshot from MediaProjection
 * to the agent command worker.
 */
internal class ScreenshotFrameBuffer(timeoutMillis: Long) {
    private val ready = CountDownLatch(1)
    private val timeout = timeoutMillis.coerceAtLeast(0)
    @Volatile private var frame: ByteArray? = null

    fun publish(bytes: ByteArray) {
        frame = bytes.copyOf()
        ready.countDown()
    }

    fun await(): ByteArray? {
        if (!ready.await(timeout, TimeUnit.MILLISECONDS)) return null
        return frame?.copyOf()
    }
}
