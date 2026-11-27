package com.momken.phoneagent.permissions

/** Pure selector matching shared by accessibility actions and unit tests. */
internal object AccessibilitySelectorMatcher {
    fun matches(selector: String, text: String, description: String, viewId: String, value: String): Boolean {
        val needle = value.trim()
        if (needle.isEmpty()) return false
        return when (selector) {
            "text" -> text.contains(needle, ignoreCase = true) || description.contains(needle, ignoreCase = true)
            "description" -> description.contains(needle, ignoreCase = true)
            "view_id" -> viewId == needle
            else -> false
        }
    }
}
