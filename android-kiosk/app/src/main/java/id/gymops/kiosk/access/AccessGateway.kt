package id.gymops.kiosk.access

import android.os.Handler
import android.os.Looper
import java.util.UUID

interface AccessGateway : AutoCloseable {
	fun warmUp(deviceId: String, branchId: String) {}

    fun evaluate(
        subjectReference: String,
		matchScore: Int,
        deviceId: String,
        branchId: String,
        callback: (AccessDecision) -> Unit,
    )

	fun evaluateFallback(
		code: String,
		deviceId: String,
		branchId: String,
		callback: (AccessDecision) -> Unit,
	) {
		callback(AccessDecision.Unavailable("Kode akses belum tersedia"))
	}

	@Suppress("EmptyFunctionBlock")
	override fun close() {}
}

sealed interface AccessDecision {
    data class Granted(
        val visitId: String,
        val displayName: String,
        val membershipLabel: String,
    ) : AccessDecision

    data class Denied(
        val reasonCode: String,
        val safeMessage: String,
        val supportCode: String,
    ) : AccessDecision

    data class Unavailable(val safeMessage: String) : AccessDecision
}

class MockAccessGateway(
    private val handler: Handler = Handler(Looper.getMainLooper()),
) : AccessGateway {
    override fun evaluate(
        subjectReference: String,
		matchScore: Int,
        deviceId: String,
        branchId: String,
        callback: (AccessDecision) -> Unit,
    ) {
        handler.postDelayed({
            callback(
                when (subjectReference) {
                    "subject-active-001" -> AccessDecision.Granted(
                        visitId = "visit-${UUID.randomUUID()}",
                        displayName = "Andi",
                        membershipLabel = "All Club · Aktif",
                    )
                    "subject-expired-002" -> AccessDecision.Denied(
                        reasonCode = "MEMBERSHIP_EXPIRED",
                        safeMessage = "Membership perlu diperbarui",
                        supportCode = "A-102",
                    )
                    else -> AccessDecision.Denied(
                        reasonCode = "ACCESS_NOT_FOUND",
                        safeMessage = "Akses belum dapat diverifikasi",
                        supportCode = "A-404",
                    )
                },
            )
        }, EVALUATION_DELAY_MS)
    }

    private companion object {
        const val EVALUATION_DELAY_MS = 350L
    }
}
