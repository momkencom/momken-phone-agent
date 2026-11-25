package com.momken.phoneagent.agent

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.os.Build
import android.util.Log
import com.momken.phoneagent.AgentAutoStartPolicy
import com.momken.phoneagent.DeviceCredentialStore

class AgentAutoStartReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent?) {
        val prefs = context.getSharedPreferences("agent", Context.MODE_PRIVATE)
        val endpoint = prefs.getString("endpoint", "").orEmpty()
        val deviceKey = DeviceCredentialStore.read(context).orEmpty()
        if (!prefs.getBoolean("enabled", false) || !AgentAutoStartPolicy.shouldStart(intent?.action, endpoint, deviceKey)) {
            Log.i(TAG, "Skipping auto-start: no saved device pairing or unsupported broadcast")
            return
        }
        Log.i(TAG, "Restoring phone agent after app update/device boot")
        val service = Intent(context, AgentForegroundService::class.java)
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) context.startForegroundService(service)
        else context.startService(service)
    }

    companion object { private const val TAG = "MomkenAgentRestore" }
}
