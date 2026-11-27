package com.momken.phoneagent

data class AppLaunchSnapshot(val launchable: Boolean, val action: String?, val component: String?, val categories: List<String>) {
    companion object {
        fun create(action: String?, component: String?, categories: Array<String>?): AppLaunchSnapshot =
            AppLaunchSnapshot(component != null, action, component, categories.orEmpty().filter { it.isNotBlank() }.distinct().take(20))
    }
}
