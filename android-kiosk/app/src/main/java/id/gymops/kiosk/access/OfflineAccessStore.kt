package id.gymops.kiosk.access

import android.content.Context
import org.json.JSONArray
import org.json.JSONObject
import java.time.Instant

class OfflineAccessStore(context: Context) {
    private val preferences = context.getSharedPreferences("gymops_offline_access", Context.MODE_PRIVATE)

    fun replaceEntitlements(items: JSONArray) {
        preferences.edit()
            .putString(KEY_ENTITLEMENTS, items.toString())
            .putString(KEY_REFRESHED_AT, Instant.now().toString())
            .apply()
    }

    fun entitlement(subjectReference: String, at: Instant): JSONObject? {
        val refreshedAt = preferences.getString(KEY_REFRESHED_AT, null)?.let { runCatching { Instant.parse(it) }.getOrNull() }
        if (refreshedAt == null || refreshedAt.plusSeconds(MAX_CACHE_AGE_SECONDS).isBefore(at)) return null
        val items = JSONArray(preferences.getString(KEY_ENTITLEMENTS, "[]"))
        for (index in 0 until items.length()) {
            val item = items.getJSONObject(index)
            if (item.optString("subjectReference") == subjectReference &&
                at.isBefore(Instant.parse(item.getString("expiresOn"))) &&
                !at.isBefore(Instant.parse(item.getString("startsOn")))) {
                return item
            }
        }
        return null
    }

    fun enqueue(event: JSONObject) {
        val items = pendingEvents()
        items.put(event)
        preferences.edit().putString(KEY_PENDING, items.toString()).apply()
    }

    fun pendingEvents(): JSONArray = JSONArray(preferences.getString(KEY_PENDING, "[]"))

    fun hasRecentPending(subjectReference: String, at: Instant): Boolean {
        val items = pendingEvents()
        for (index in 0 until items.length()) {
            val item = items.getJSONObject(index)
            if (item.optString("subjectReference") == subjectReference) {
                val occurredAt = runCatching { Instant.parse(item.getString("occurredAt")) }.getOrNull() ?: continue
                if (!occurredAt.plusSeconds(ANTI_PASSBACK_SECONDS).isBefore(at)) return true
            }
        }
        return false
    }

    fun clearPending() {
        preferences.edit().remove(KEY_PENDING).apply()
    }

    private companion object {
        const val KEY_ENTITLEMENTS = "entitlements"
        const val KEY_REFRESHED_AT = "refreshed_at"
        const val KEY_PENDING = "pending_events"
        const val MAX_CACHE_AGE_SECONDS = 24 * 60 * 60L
        const val ANTI_PASSBACK_SECONDS = 5 * 60L
    }
}
