package id.gymops.kiosk.scanner

interface FingerprintScanner : AutoCloseable {
    val deviceName: String

    fun initialize(callback: (ScannerStatus) -> Unit)

    fun identify(callback: (FingerprintResult) -> Unit)

    fun enroll(
        subjectReference: String,
        requiredSamples: Int = 3,
        callback: (EnrollmentProgress) -> Unit,
    )

    fun cancel()

    override fun close()
}

sealed interface ScannerStatus {
    data object Ready : ScannerStatus
    data class Unavailable(val safeMessage: String) : ScannerStatus
}

sealed interface FingerprintResult {
    data class Match(
        val subjectReference: String,
        val scoreBand: MatchScoreBand,
		val matchScore: Int,
    ) : FingerprintResult

    data object NoMatch : FingerprintResult
    data object PoorQuality : FingerprintResult
    data object DeviceDisconnected : FingerprintResult
    data class Failure(val safeMessage: String) : FingerprintResult
}

enum class MatchScoreBand {
    ACCEPTED,
    REVIEW,
}

sealed interface EnrollmentProgress {
    data class SampleAccepted(val accepted: Int, val required: Int) : EnrollmentProgress
    data class SampleRejected(val safeMessage: String) : EnrollmentProgress
    data class Completed(val templateReference: String) : EnrollmentProgress
    data class Failed(val safeMessage: String) : EnrollmentProgress
}
