package com.momken.phoneagent

import okhttp3.HttpUrl.Companion.toHttpUrlOrNull
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.Response
import okhttp3.WebSocket
import okhttp3.WebSocketListener
import org.json.JSONObject
import java.util.concurrent.TimeUnit

/** A short-lived, device-bound screen session delivered by the paired-device API. */
data class ScreenSessionTicket(val sessionId: String, val deviceTicket: String) {
    init {
        require(sessionId.matches(Regex("[A-Za-z0-9_-]{24,128}"))) { "Invalid screen session ID" }
        require(deviceTicket.matches(Regex("[A-Za-z0-9_-]{32,128}"))) { "Invalid screen session ticket" }
    }
}

/** Handles ticket retrieval and the authenticated-by-ticket WebSocket signaling channel. */
class DeviceScreenStreamClient {
    private val client = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(0, TimeUnit.MILLISECONDS)
        .pingInterval(25, TimeUnit.SECONDS)
        .build()

    fun fetchPendingTicket(baseUrl: String, deviceToken: String): ScreenSessionTicket? {
        require(AgentEndpoint.isAllowed(baseUrl)) { "Screen stream endpoint is not allowed" }
        require(deviceToken.length >= 32) { "Invalid paired device credential" }
        val endpoint = baseUrl.trimEnd('/') + "/screenstream/device-ticket"
        val request = Request.Builder().url(endpoint).header("Authorization", "Bearer $deviceToken").get().build()
        client.newCall(request).execute().use { response ->
            if (response.code == 204) return null
            if (!response.isSuccessful) throw IllegalStateException("Screen ticket request rejected (HTTP ${response.code})")
            val payload = JSONObject(response.body?.string().orEmpty())
            return ScreenSessionTicket(payload.optString("sessionId"), payload.optString("deviceTicket"))
        }
    }

    fun connect(
        baseUrl: String,
        ticket: ScreenSessionTicket,
        listener: WebSocketListener
    ): WebSocket {
        val url = signalingUrl(baseUrl, ticket.sessionId, ticket.deviceTicket)
        val origin = baseUrl.toHttpUrlOrNull() ?: throw IllegalArgumentException("Invalid screen stream endpoint")
        val request = Request.Builder().url(url).header("Origin", origin.newBuilder().encodedPath("/").query(null).fragment(null).build().toString().trimEnd('/')).build()
        return client.newWebSocket(request, listener)
    }

    fun close() {
        client.dispatcher.cancelAll()
        client.connectionPool.evictAll()
    }

    companion object {
        fun signalingUrl(baseUrl: String, sessionId: String, ticket: String): String {
            require(AgentEndpoint.isAllowed(baseUrl)) { "Screen stream endpoint is not allowed" }
            val base = baseUrl.toHttpUrlOrNull() ?: throw IllegalArgumentException("Invalid screen stream endpoint")
            require(sessionId.matches(Regex("[A-Za-z0-9_-]{24,128}"))) { "Invalid screen session ID" }
            require(ticket.matches(Regex("[A-Za-z0-9_-]{32,128}"))) { "Invalid screen session ticket" }
            val httpUrl = base.newBuilder()
                .encodedPath("/screenstream/signal")
                .query(null)
                .addQueryParameter("session", sessionId)
                .addQueryParameter("role", "device")
                .addQueryParameter("ticket", ticket)
                .build().toString()
            return if (base.isHttps) httpUrl.replaceFirst("https://", "wss://")
            else httpUrl.replaceFirst("http://", "ws://")
        }
    }
}
