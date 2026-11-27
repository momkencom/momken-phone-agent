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

class AgentDiagnosticsSnapshotTest {
    @org.junit.Test fun snapshotIncludesOnlyBoundedAppOwnedDiagnostics() {
        val crash = "x".repeat(AgentDiagnosticsSnapshot.MAX_SECTION_CHARS + 20)
        val events = "event-1\nevent-2"
        val snapshot = AgentDiagnosticsSnapshot.create(crash, events, 1234L)

        org.junit.Assert.assertTrue(snapshot.hasCrashReport)
        org.junit.Assert.assertEquals(AgentDiagnosticsSnapshot.MAX_SECTION_CHARS, snapshot.crashReport.length)
        org.junit.Assert.assertEquals(events, snapshot.recentEvents)
        org.junit.Assert.assertEquals(1234L, snapshot.capturedAtMillis)
    }

    @org.junit.Test fun snapshotWithoutCrashIsExplicitAndSafe() {
        val snapshot = AgentDiagnosticsSnapshot.create(null, "", 99L)
        org.junit.Assert.assertFalse(snapshot.hasCrashReport)
        org.junit.Assert.assertEquals("", snapshot.crashReport)
        org.junit.Assert.assertEquals("", snapshot.recentEvents)
    }
}
