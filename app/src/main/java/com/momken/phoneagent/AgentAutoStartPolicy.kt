package com.momken.phoneagent

/** Only restore the agent when the owner previously paired it with a valid endpoint and key. */
object AgentAutoStartPolicy {
    const val ACTION_BOOT_COMPLETED = "android.intent.action.BOOT_COMPLETED"
    const val ACTION_MY_PACKAGE_REPLACED = "android.intent.action.MY_PACKAGE_REPLACED"

    fun shouldStart(action: String?, endpoint: String, deviceKey: String): Boolean {
        if (action != ACTION_BOOT_COMPLETED && action != ACTION_MY_PACKAGE_REPLACED) return false
        return AgentEndpoint.isAllowed(endpoint) && deviceKey.length >= 16
    }
}
