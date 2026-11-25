package com.momken.phoneagent.agent

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class CommandPolicyTest {
    @Test fun fullControlUsesPersistentDeviceConsentInsteadOfPerCommandApproval() {
        listOf("open_url", "read_page", "list_files", "tap", "type_text", "install_app", "uninstall_app", "get_device_info").forEach {
            assertFalse("$it must not prompt again after full-control consent", CommandPolicy.requiresApproval(it))
        }
    }

    @Test fun unknownCommandsRemainDeniedByDefault() {
        assertTrue(CommandPolicy.requiresApproval("unknown_shell"))
        assertFalse(CommandPolicy.isAllowed(ControlModePolicy.READ_ONLY, "tap"))
        assertTrue(CommandPolicy.isAllowed(ControlModePolicy.FULL_CONTROL, "tap"))
        assertFalse(CommandPolicy.isAllowed(ControlModePolicy.OFF, "get_device_info"))
    }
}
