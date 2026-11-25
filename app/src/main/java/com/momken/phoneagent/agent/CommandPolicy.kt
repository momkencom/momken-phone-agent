package com.momken.phoneagent.agent

/** Compatibility facade: command access is governed by the user's persistent control mode. */
object CommandPolicy {
    fun isAllowed(mode: String, command: String): Boolean = ControlModePolicy.isAllowed(mode, command)
    fun requiresApproval(command: String): Boolean = !ControlModePolicy.isAllowed(ControlModePolicy.FULL_CONTROL, command)
}
