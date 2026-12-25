package id.gymops.kiosk

import android.os.Handler
import android.os.Looper
import id.gymops.kiosk.access.AccessDecision
import id.gymops.kiosk.access.AccessGateway
import id.gymops.kiosk.scanner.FingerprintResult
import id.gymops.kiosk.scanner.FingerprintScanner
import id.gymops.kiosk.scanner.MatchScoreBand
import id.gymops.kiosk.scanner.ScannerStatus

class KioskController(
    private val scanner: FingerprintScanner,
    private val accessGateway: AccessGateway,
    private val handler: Handler = Handler(Looper.getMainLooper()),
    private val deviceId: String = "poc-device-001",
    private val branchId: String = "poc-branch-001",
) : AutoCloseable {
    var onStateChanged: (KioskState) -> Unit = {}

    private var busy = false
    private var closed = false
    private val resetRunnable = Runnable { showReady() }

    fun start() {
		accessGateway.warmUp(deviceId, branchId)
        emit(KioskState.Starting())
        scanner.initialize { status ->
            when (status) {
                ScannerStatus.Ready -> showReady()
                is ScannerStatus.Unavailable -> emit(
                    KioskState.Assistance(
                        title = "Scanner belum siap",
                        instruction = status.safeMessage,
                    ),
                )
            }
        }
    }

    fun scan() {
        if (busy || closed) return
        busy = true
        cancelReset()
        emit(KioskState.Scanning())
        scanner.identify(::handleFingerprintResult)
    }

    fun reset() {
        scanner.cancel()
        showReady()
    }

	fun useFallbackCode(code: String) {
		if (busy || closed || code.isBlank()) return
		busy = true
		cancelReset()
		emit(KioskState.Evaluating("Memeriksa kode akses sementara…"))
		accessGateway.evaluateFallback(code.trim(), deviceId, branchId, ::handleAccessDecision)
	}

    private fun handleFingerprintResult(result: FingerprintResult) {
        when (result) {
            is FingerprintResult.Match -> {
                if (result.scoreBand == MatchScoreBand.REVIEW) {
                    finish(
                        KioskState.Assistance(
                            title = "Perlu verifikasi staf",
                            instruction = "Hasil fingerprint belum cukup yakin. Silakan ke front desk.",
                        ),
                    )
                    return
                }
                emit(KioskState.Evaluating())
                accessGateway.evaluate(
                    subjectReference = result.subjectReference,
					matchScore = result.matchScore,
                    deviceId = deviceId,
                    branchId = branchId,
                    callback = ::handleAccessDecision,
                )
            }
            FingerprintResult.NoMatch -> finish(
                KioskState.Assistance(
                    title = "Fingerprint belum dikenali",
                    instruction = "Coba sekali lagi atau minta bantuan front desk.",
                ),
            )
            FingerprintResult.PoorQuality -> finish(
                KioskState.Retry(
                    title = "Posisi jari belum tepat",
                    instruction = "Bersihkan dan letakkan seluruh ujung jari secara rata.",
                ),
            )
            FingerprintResult.DeviceDisconnected -> finish(
                KioskState.Assistance(
                    title = "Scanner terputus",
                    instruction = "Silakan gunakan bantuan front desk sementara perangkat diperiksa.",
                ),
            )
            is FingerprintResult.Failure -> finish(
                KioskState.Assistance(
                    title = "Fingerprint belum dapat diproses",
                    instruction = result.safeMessage,
                ),
            )
        }
    }

    private fun handleAccessDecision(decision: AccessDecision) {
        when (decision) {
            is AccessDecision.Granted -> finish(
                KioskState.Granted(
                    displayName = decision.displayName,
                    membershipLabel = decision.membershipLabel,
                ),
            )
            is AccessDecision.Denied -> finish(
                KioskState.Denied(
                    safeMessage = decision.safeMessage,
                    supportCode = decision.supportCode,
                ),
            )
            is AccessDecision.Unavailable -> finish(
                KioskState.Assistance(
                    title = "Sistem sedang tidak terhubung",
                    instruction = decision.safeMessage,
                ),
            )
        }
    }

    private fun finish(state: KioskState) {
        busy = false
        emit(state)
        handler.postDelayed(resetRunnable, RESULT_DISPLAY_MS)
    }

    private fun showReady() {
        if (closed) return
        busy = false
        cancelReset()
        emit(KioskState.Ready(scanner.deviceName))
    }

    private fun cancelReset() {
        handler.removeCallbacks(resetRunnable)
    }

    private fun emit(state: KioskState) {
        if (!closed) onStateChanged(state)
    }

    override fun close() {
        closed = true
        cancelReset()
        scanner.close()
        accessGateway.close()
        onStateChanged = {}
    }

    private companion object {
        const val RESULT_DISPLAY_MS = 4_500L
    }
}
