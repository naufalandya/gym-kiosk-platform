package id.gymops.kiosk.scanner

import android.os.Handler
import android.os.Looper
import java.util.UUID

class MockFingerprintScanner(
    private val handler: Handler = Handler(Looper.getMainLooper()),
) : FingerprintScanner {
    override val deviceName: String = "Mock USB Scanner"

    var nextScenario: Scenario = Scenario.GRANTED

    private var generation: Long = 0
    private var closed = false

    override fun initialize(callback: (ScannerStatus) -> Unit) {
        handler.post {
            callback(
                if (closed) ScannerStatus.Unavailable("Scanner belum tersedia")
                else ScannerStatus.Ready,
            )
        }
    }

    override fun identify(callback: (FingerprintResult) -> Unit) {
        val requestGeneration = ++generation
        val scenario = nextScenario
        handler.postDelayed({
            if (closed || requestGeneration != generation) return@postDelayed
            callback(
                when (scenario) {
                    Scenario.GRANTED -> FingerprintResult.Match(
                        subjectReference = "subject-active-001",
                        scoreBand = MatchScoreBand.ACCEPTED,
						matchScore = 92,
                    )
                    Scenario.ACCESS_DENIED -> FingerprintResult.Match(
                        subjectReference = "subject-expired-002",
                        scoreBand = MatchScoreBand.ACCEPTED,
						matchScore = 91,
                    )
                    Scenario.NO_MATCH -> FingerprintResult.NoMatch
                    Scenario.POOR_QUALITY -> FingerprintResult.PoorQuality
                    Scenario.DEVICE_DISCONNECTED -> FingerprintResult.DeviceDisconnected
                },
            )
        }, CAPTURE_DELAY_MS)
    }

    override fun enroll(
        subjectReference: String,
        requiredSamples: Int,
        callback: (EnrollmentProgress) -> Unit,
    ) {
        val requestGeneration = ++generation
        (1..requiredSamples).forEach { sample ->
            handler.postDelayed({
                if (closed || requestGeneration != generation) return@postDelayed
                callback(EnrollmentProgress.SampleAccepted(sample, requiredSamples))
                if (sample == requiredSamples) {
                    callback(
                        EnrollmentProgress.Completed(
                            templateReference = "mock-template-${UUID.randomUUID()}",
                        ),
                    )
                }
            }, sample * ENROLLMENT_SAMPLE_DELAY_MS)
        }
    }

    override fun cancel() {
        generation++
    }

    override fun close() {
        closed = true
        cancel()
    }

    enum class Scenario {
        GRANTED,
        ACCESS_DENIED,
        NO_MATCH,
        POOR_QUALITY,
        DEVICE_DISCONNECTED,
    }

    private companion object {
        const val CAPTURE_DELAY_MS = 850L
        const val ENROLLMENT_SAMPLE_DELAY_MS = 450L
    }
}
