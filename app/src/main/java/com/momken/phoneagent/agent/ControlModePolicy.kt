package com.momken.phoneagent.agent

object ControlModePolicy {
    const val OFF = "off"
    const val READ_ONLY = "read_only"
    const val FULL_CONTROL = "full_control"

    private val readOnlyTools = setOf(
        "get_device_info", "get_agent_diagnostics", "get_agent_process_info", "get_app_storage_info", "get_network_status", "get_agent_connection_status", "get_app_state", "assert_app_state", "get_device_metrics", "get_device_display_info", "get_app_info", "get_app_build_info", "get_app_permissions", "get_app_components", "get_app_launch_info", "list_apps", "read_page", "get_screen_state",
        "wait_for_element", "take_screenshot"
    )
    private val supportedTools = readOnlyTools + setOf(
        "open_chrome", "swipe", "long_press", "press_back", "press_home", "tap", "type_text",
        "click_element", "focus_element", "set_element_text", "scroll", "open_app", "install_app", "wait_for_screen_change"
    )

    fun requiresScreenCaptureConsent(mode: String): Boolean = mode == FULL_CONTROL

    /** Full control must never be persisted until Android screen capture actually starts. */
    fun modeAfterScreenCaptureStart(requestedMode: String, captureStarted: Boolean): String =
        if (requestedMode == FULL_CONTROL && !captureStarted) READ_ONLY else requestedMode
    fun isAllowed(mode: String, command: String): Boolean = when (mode) {
        READ_ONLY -> command in readOnlyTools
        FULL_CONTROL -> command in supportedTools
        else -> false
    }
}
