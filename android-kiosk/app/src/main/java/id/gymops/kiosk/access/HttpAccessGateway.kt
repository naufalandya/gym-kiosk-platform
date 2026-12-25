package id.gymops.kiosk.access

import android.content.Context
import android.os.Handler
import android.os.Looper
import id.gymops.kiosk.BuildConfig
import org.json.JSONArray
import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL
import java.time.Instant
import java.util.UUID
import java.util.concurrent.ExecutorService
import java.util.concurrent.Executors

class HttpAccessGateway(
    context: Context,
    private val apiBaseUrl: String,
    private val deviceToken: String,
    private val handler: Handler = Handler(Looper.getMainLooper()),
    private val executor: ExecutorService = Executors.newSingleThreadExecutor(),
) : AccessGateway {
    private val offlineStore = OfflineAccessStore(context.applicationContext)

    @Volatile
    private var closed = false

    override fun warmUp(deviceId: String, branchId: String) {
        if (closed) return
        executor.execute { runCatching { maintain(deviceId, branchId) } }
    }

    override fun evaluate(
        subjectReference: String,
		matchScore: Int,
        deviceId: String,
        branchId: String,
        callback: (AccessDecision) -> Unit,
    ) {
        if (closed) return
        executor.execute {
            runCatching { maintain(deviceId, branchId) }
            val occurredAt = Instant.now()
            val event = fingerprintEvent(UUID.randomUUID().toString(), subjectReference, matchScore, deviceId, branchId, occurredAt, false)
            val decision = try {
                parseDecision(post("/kiosk/access/evaluate", event))
            } catch (_: Exception) {
                offlineDecision(event, subjectReference, occurredAt)
            }
            dispatch(callback, decision)
        }
    }

    override fun evaluateFallback(
        code: String,
        deviceId: String,
        branchId: String,
        callback: (AccessDecision) -> Unit,
    ) {
        if (closed) return
        executor.execute {
            val body = JSONObject()
                .put("eventId", UUID.randomUUID().toString())
                .put("deviceId", deviceId)
                .put("branchId", branchId)
                .put("code", code)
                .put("occurredAt", Instant.now().toString())
            val decision = runCatching { parseDecision(post("/kiosk/access/fallback", body)) }
                .getOrElse { AccessDecision.Unavailable("Kode belum dapat diverifikasi. Silakan kembali ke front desk.") }
            dispatch(callback, decision)
        }
    }

    private fun maintain(deviceId: String, branchId: String) {
        post(
            "/kiosk/heartbeat",
            JSONObject()
                .put("deviceId", deviceId)
                .put("branchId", branchId)
                .put("appVersion", BuildConfig.VERSION_CODE)
                .put("scannerState", "READY"),
        )
        val pending = offlineStore.pendingEvents()
        if (pending.length() > 0) {
            post("/kiosk/access/sync", JSONObject().put("events", pending))
            offlineStore.clearPending()
        }
        val encodedDevice = java.net.URLEncoder.encode(deviceId, Charsets.UTF_8.name())
        val encodedBranch = java.net.URLEncoder.encode(branchId, Charsets.UTF_8.name())
        val response = get("/kiosk/entitlements?device_id=$encodedDevice&branch_id=$encodedBranch")
        offlineStore.replaceEntitlements(response.optJSONArray("items") ?: JSONArray())
    }

    private fun offlineDecision(event: JSONObject, subjectReference: String, occurredAt: Instant): AccessDecision {
		if (offlineStore.hasRecentPending(subjectReference, occurredAt)) {
			return AccessDecision.Denied("ANTI_PASSBACK", "Check-in offline sudah tercatat beberapa saat lalu", "OFFLINE")
		}
        val entitlement = runCatching { offlineStore.entitlement(subjectReference, occurredAt) }.getOrNull()
            ?: return AccessDecision.Unavailable("Koneksi terputus dan akses offline tidak tersedia. Silakan ke front desk.")
        event.put("offline", true)
        offlineStore.enqueue(event)
        return AccessDecision.Granted(
            visitId = "offline-${event.getString("eventId")}",
            displayName = entitlement.optString("displayName", "Member"),
            membershipLabel = entitlement.optString("membershipLabel", "Membership aktif") + " · Offline",
        )
    }

    private fun fingerprintEvent(
        eventId: String,
        subjectReference: String,
		matchScore: Int,
        deviceId: String,
        branchId: String,
        occurredAt: Instant,
        offline: Boolean,
    ) = JSONObject()
        .put("eventId", eventId)
        .put("deviceId", deviceId)
        .put("branchId", branchId)
        .put("subjectReference", subjectReference)
        .put("scoreBand", "ACCEPTED")
		.put("matchScore", matchScore)
        .put("occurredAt", occurredAt.toString())
        .put("offline", offline)

    private fun post(path: String, body: JSONObject): JSONObject = request(path, "POST", body)

    private fun get(path: String): JSONObject = request(path, "GET", null)

    private fun request(path: String, method: String, body: JSONObject?): JSONObject {
        val connection = URL(apiBaseUrl.trimEnd('/') + path).openConnection() as HttpURLConnection
        return try {
            connection.requestMethod = method
            connection.connectTimeout = CONNECT_TIMEOUT_MS
            connection.readTimeout = READ_TIMEOUT_MS
            connection.setRequestProperty("Authorization", "Bearer $deviceToken")
            connection.setRequestProperty("Content-Type", "application/json; charset=utf-8")
            if (body != null) {
                connection.doOutput = true
                connection.outputStream.use { it.write(body.toString().toByteArray(Charsets.UTF_8)) }
            }
            val status = connection.responseCode
            val responseText = (if (status in 200..299) connection.inputStream else connection.errorStream)
                ?.bufferedReader(Charsets.UTF_8)
                ?.use { it.readText() }
                .orEmpty()
            if (status !in 200..299) throw IllegalStateException("HTTP $status")
            JSONObject(responseText)
        } finally {
            connection.disconnect()
        }
    }

    private fun parseDecision(json: JSONObject): AccessDecision {
        return if (json.optBoolean("granted")) {
            AccessDecision.Granted(
                visitId = json.optString("visitId"),
                displayName = json.optString("displayName", "Member"),
                membershipLabel = json.optString("membershipLabel", "Membership aktif"),
            )
        } else {
            AccessDecision.Denied(
                reasonCode = json.optString("decisionCode", "ACCESS_DENIED"),
                safeMessage = json.optString("safeMessage", "Akses belum dapat diberikan"),
                supportCode = json.optString("supportCode"),
            )
        }
    }

    private fun dispatch(callback: (AccessDecision) -> Unit, decision: AccessDecision) {
        if (!closed) handler.post { if (!closed) callback(decision) }
    }

    override fun close() {
        closed = true
        executor.shutdownNow()
    }

    private companion object {
        const val CONNECT_TIMEOUT_MS = 4_000
        const val READ_TIMEOUT_MS = 6_000
    }
}
