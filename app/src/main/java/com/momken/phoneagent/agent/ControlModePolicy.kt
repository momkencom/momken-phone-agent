package com.momken.phoneagent.agent

object ControlModePolicy {
    const val OFF = "off"
    const val READ_ONLY = "read_only"
    const val FULL_CONTROL = "full_control"

    private val readOnlyTools = setOf(
        "get_device_info", "get_app_info", "list_apps", "read_page", "get_screen_state",
        "wait_for_element", "take_screenshot", "get_notifications", "list_files", "read_file",
        "browse_storage", "download_file", "list_media", "open_media", "play_music",
        "search_sms", "list_call_logs", "search_contacts", "get_contact", "wait_for_notification"
    )
    private val supportedTools = readOnlyTools + setOf(
        "open_url", "swipe", "long_press", "press_back", "press_home", "tap", "type_text",
        "click_element", "focus_element", "set_element_text", "scroll", "wait_for_screen_change",
        "open_app", "install_app", "uninstall_app", "create_file", "write_file", "delete_file",
        "rename_file", "create_directory", "upload_file", "move_file", "send_sms",
        "save_contact", "edit_contact", "delete_contact", "export_app_apk", "create_music_playlist"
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
