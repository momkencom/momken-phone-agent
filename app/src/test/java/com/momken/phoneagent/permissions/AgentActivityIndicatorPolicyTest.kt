package com.momken.phoneagent.permissions

import org.junit.Assert.assertEquals
import org.junit.Test

class AgentActivityIndicatorPolicyTest {
    @Test fun keepsFastAgentActionsVisibleForAtLeastOneSecond() {
        assertEquals(900L, AgentActivityIndicatorPolicy.clearDelayMs(shownAtMs = 1000L, nowMs = 1100L))
    }

    @Test fun clearsImmediatelyAfterMinimumVisibleDuration() {
        assertEquals(0L, AgentActivityIndicatorPolicy.clearDelayMs(shownAtMs = 1000L, nowMs = 2000L))
    }

    @Test fun neverReturnsNegativeDelayWhenClockMovesBackwards() {
        assertEquals(1000L, AgentActivityIndicatorPolicy.clearDelayMs(shownAtMs = 2000L, nowMs = 1000L))
    }
}
