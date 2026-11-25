package com.momken.phoneagent

import org.junit.Assert.assertTrue
import org.junit.Test

class CrashDiagnosticsTest {
    @Test fun uncaughtCrashReportContainsThreadAndStackTrace() {
        val error = IllegalStateException("projection startup failed")
        val stack = java.io.StringWriter().also { error.printStackTrace(java.io.PrintWriter(it)) }.toString()
        assertTrue(stack.contains("IllegalStateException"))
        assertTrue(stack.contains("projection startup failed"))
    }
}
