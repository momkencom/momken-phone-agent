package com.momken.phoneagent.agent

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class AgentToolPolicyTest {
    @Test fun inspectionToolsAreAvailableInReadOnlyMode() {
        listOf("get_app_info", "wait_for_element").forEach {
            assertTrue("$it should be read-only", ControlModePolicy.isAllowed(ControlModePolicy.READ_ONLY, it))
        }
        assertFalse("wait_for_screen_change needs screen capture", ControlModePolicy.isAllowed(ControlModePolicy.READ_ONLY, "wait_for_screen_change"))
    }

    @Test fun visualWaitRequiresFullControlAndIsSupported() {
        assertTrue(ControlModePolicy.isAllowed(ControlModePolicy.FULL_CONTROL, "wait_for_screen_change"))
    }
}
