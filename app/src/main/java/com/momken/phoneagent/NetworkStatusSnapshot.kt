package com.momken.phoneagent

data class NetworkStatusSnapshot(
    val hasActiveNetwork: Boolean,
    val hasInternetCapability: Boolean,
    val isValidated: Boolean,
    val isMetered: Boolean,
    val transports: List<String>,
) {
    companion object {
        private val allowedTransports = setOf("wifi", "cellular", "ethernet", "vpn", "bluetooth", "usb", "lowpan", "wifi_aware")

        fun create(
            hasActiveNetwork: Boolean,
            hasInternetCapability: Boolean,
            isValidated: Boolean,
            isMetered: Boolean,
            transports: List<String>,
        ) = NetworkStatusSnapshot(
            hasActiveNetwork = hasActiveNetwork,
            hasInternetCapability = hasActiveNetwork && hasInternetCapability,
            isValidated = hasActiveNetwork && hasInternetCapability && isValidated,
            isMetered = hasActiveNetwork && isMetered,
            transports = if (hasActiveNetwork) transports.filter { it in allowedTransports }.distinct() else emptyList(),
        )
    }
}
