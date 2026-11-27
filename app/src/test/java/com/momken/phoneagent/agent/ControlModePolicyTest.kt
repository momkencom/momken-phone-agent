package com.momken.phoneagent.agent

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ControlModePolicyTest {
    @Test fun readOnlyAllowsOnlyInspectionAndReadOperations() {
        listOf("get_device_info", "get_agent_diagnostics", "get_agent_process_info", "get_app_storage_info", "get_network_status", "get_agent_connection_status", "get_device_display_info", "get_app_info", "get_app_build_info", "get_app_permissions", "get_app_components", "get_app_launch_info", "list_apps", "assert_app_state", "read_page", "get_screen_state", "wait_for_element", "take_screenshot").forEach {
            assertTrue("$it should be read-only", ControlModePolicy.isAllowed(ControlModePolicy.READ_ONLY, it))
        }
        listOf("tap", "swipe", "long_press", "press_back", "press_home", "type_text", "open_url", "open_chrome", "open_app", "install_app", "uninstall_app", "click_element", "focus_element", "set_element_text", "scroll", "create_file", "write_file", "delete_file", "rename_file", "create_directory", "upload_file", "move_file", "send_sms", "save_contact", "edit_contact", "delete_contact", "export_app_apk", "create_music_playlist", "get_notifications", "list_files", "search_contacts", "list_media").forEach {
            assertFalse("$it must be blocked in read-only mode", ControlModePolicy.isAllowed(ControlModePolicy.READ_ONLY, it))
        }
    }

    @Test fun fullControlAllowsEveryCurrentlySupportedToolWithoutPerCommandApproval() {
        listOf("get_device_info", "get_agent_diagnostics", "get_agent_process_info", "get_app_storage_info", "get_network_status", "get_agent_connection_status", "get_device_display_info", "get_app_info", "get_app_build_info", "get_app_permissions", "get_app_components", "get_app_launch_info", "list_apps", "assert_app_state", "read_page", "get_screen_state", "wait_for_element", "take_screenshot", "wait_for_screen_change", "tap", "swipe", "long_press", "press_back", "press_home", "type_text", "open_chrome", "open_app", "install_app", "click_element", "focus_element", "set_element_text", "scroll").forEach {
            assertTrue("$it should be available in full-control mode", ControlModePolicy.isAllowed(ControlModePolicy.FULL_CONTROL, it))
        }
    }

    @Test fun removedPersonalDataAndStorageToolsAreUnavailableInEveryMode() {
        listOf("browse_storage", "download_file", "list_media", "search_sms", "list_call_logs", "search_contacts", "get_contact", "wait_for_notification", "upload_file", "move_file", "send_sms", "save_contact", "edit_contact", "delete_contact", "export_app_apk", "create_music_playlist", "get_notifications", "list_files", "read_file").forEach {
            assertFalse("$it must be unavailable in read-only mode", ControlModePolicy.isAllowed(ControlModePolicy.READ_ONLY, it))
            assertFalse("$it must be unavailable in full-control mode", ControlModePolicy.isAllowed(ControlModePolicy.FULL_CONTROL, it))
        }
    }

    @Test fun selectingFullControlRequiresStartingScreenCaptureConsentFlow() {
        assertTrue(ControlModePolicy.requiresScreenCaptureConsent(ControlModePolicy.FULL_CONTROL))
        assertFalse(ControlModePolicy.requiresScreenCaptureConsent(ControlModePolicy.READ_ONLY))
        assertFalse(ControlModePolicy.requiresScreenCaptureConsent(ControlModePolicy.OFF))
    }

    @Test fun failedScreenCaptureStartupNeverLeavesDeviceInFullControl() {
        assertTrue(ControlModePolicy.modeAfterScreenCaptureStart(ControlModePolicy.FULL_CONTROL, false) == ControlModePolicy.READ_ONLY)
    }

    @Test fun successfulScreenCaptureStartupEnablesRequestedFullControl() {
        assertTrue(ControlModePolicy.modeAfterScreenCaptureStart(ControlModePolicy.FULL_CONTROL, true) == ControlModePolicy.FULL_CONTROL)
    }

    @Test fun manualScreenCaptureDoesNotChangeReadOnlyMode() {
        assertTrue(ControlModePolicy.modeAfterScreenCaptureStart(ControlModePolicy.READ_ONLY, true) == ControlModePolicy.READ_ONLY)
    }

    @Test fun fullControlConsentIsRequiredEvenWhenAgentIsAlreadyRunning() {
        assertTrue(ControlModePolicy.requiresScreenCaptureConsent(ControlModePolicy.FULL_CONTROL))
    }

    @Test fun offAndUnknownCommandsAreAlwaysDenied() {
        assertFalse(ControlModePolicy.isAllowed(ControlModePolicy.OFF, "get_device_info"))
        assertFalse(ControlModePolicy.isAllowed(ControlModePolicy.FULL_CONTROL, "unknown_shell"))
    }
}
