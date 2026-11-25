package com.momken.phoneagent

import android.content.Context
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.security.MessageDigest
import java.security.SecureRandom
import java.util.UUID
import java.util.concurrent.TimeUnit
import android.util.Base64

class DevicePairingClient(private val context: Context, private val baseUrl: String = "https://dev.phone.momken.com") {
    data class Started(val deviceCode: String, val userCode: String, val verificationUri: String, val verifier: String)
    data class Result(val token: String, val deviceId: String)

    private val client = OkHttpClient.Builder().connectTimeout(10, TimeUnit.SECONDS).readTimeout(10, TimeUnit.SECONDS).build()

    fun start(): Started {
        val verifier = randomToken(32)
        val challenge = Base64.encodeToString(MessageDigest.getInstance("SHA-256").digest(verifier.toByteArray()), Base64.URL_SAFE or Base64.NO_WRAP or Base64.NO_PADDING)
        val prefs = context.getSharedPreferences("agent", Context.MODE_PRIVATE)
        val deviceId = prefs.getString("device_id", null) ?: UUID.randomUUID().toString().also { prefs.edit().putString("device_id", it).apply() }
        val body = JSONObject().put("device_id", deviceId).put("device_name", android.os.Build.MANUFACTURER + " " + android.os.Build.MODEL)
            .put("code_challenge", challenge).put("code_challenge_method", "S256")
        val request = Request.Builder().url("$baseUrl/device/pair/start").post(body.toString().toRequestBody(JSON)).build()
        client.newCall(request).execute().use { response ->
            if (!response.isSuccessful) throw IllegalStateException("تعذر بدء الربط (HTTP ${response.code})")
            val result = JSONObject(response.body?.string().orEmpty())
            val verificationUri = result.getString("verification_uri")
            val parsed = android.net.Uri.parse(verificationUri)
            require(parsed.scheme == "https" && parsed.host == "dev.phone.momken.com" && parsed.path == "/device/authorize") { "Invalid device verification URL" }
            return Started(result.getString("device_code"), result.getString("user_code"), verificationUri, verifier)
        }
    }

    fun awaitApproval(started: Started, onWaiting: () -> Unit): Result {
        repeat(140) {
            val body = JSONObject().put("device_code", started.deviceCode).put("code_verifier", started.verifier)
            val request = Request.Builder().url("$baseUrl/device/pair/token").post(body.toString().toRequestBody(JSON)).build()
            client.newCall(request).execute().use { response ->
                val payload = JSONObject(response.body?.string().orEmpty())
                when {
                    response.isSuccessful -> return Result(payload.getString("device_token"), payload.getString("device_id"))
                    response.code == 428 -> onWaiting()
                    response.code == 410 -> throw IllegalStateException("انتهت صلاحية طلب الربط؛ أعد المحاولة")
                    response.code == 403 -> throw IllegalStateException("تم رفض طلب ربط الجهاز")
                    else -> throw IllegalStateException(payload.optString("error", "تعذر إكمال الربط"))
                }
            }
            Thread.sleep(2000)
        }
        throw IllegalStateException("انتهت مهلة الربط؛ افتح صفحة الربط وحاول مرة أخرى")
    }

    fun revoke(token: String) {
        val request = Request.Builder().url("$baseUrl/device/pair/revoke").delete().header("Authorization", "Bearer $token").build()
        client.newCall(request).execute().use { if (!it.isSuccessful && it.code != 404) throw IllegalStateException("تعذر فصل الجهاز (HTTP ${it.code})") }
    }

    private fun randomToken(bytes: Int): String = ByteArray(bytes).also { SecureRandom().nextBytes(it) }
        .let { Base64.encodeToString(it, Base64.URL_SAFE or Base64.NO_WRAP or Base64.NO_PADDING) }

    companion object { private val JSON = "application/json; charset=utf-8".toMediaType() }
}
