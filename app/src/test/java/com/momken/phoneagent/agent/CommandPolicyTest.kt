package com.momken.phoneagent.agent

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class CommandPolicyTest {
    @Test fun fullControlUsesPersistentDeviceConsentInsteadOfPerCommandApproval() {
        listOf("read_page", "tap", "type_text", "install_app", "get_device_info", "open_chrome", "click_element").forEach {
            assertFalse("$it must not prompt again after full-control consent", CommandPolicy.requiresApproval(it))
        }
    }

    @Test fun removedDevelopmentNonLabCommandsAreDeniedByDefault() {
        listOf("open_url", "list_files", "uninstall_app", "send_sms", "search_contacts", "list_media", "get_notifications").forEach {
            assertTrue("$it must be unavailable", CommandPolicy.requiresApproval(it))
        }
        assertTrue(CommandPolicy.requiresApproval("unknown_shell"))
        assertFalse(CommandPolicy.isAllowed(ControlModePolicy.READ_ONLY, "tap"))
        assertTrue(CommandPolicy.isAllowed(ControlModePolicy.FULL_CONTROL, "tap"))
        assertFalse(CommandPolicy.isAllowed(ControlModePolicy.OFF, "get_device_info"))
    }
}
