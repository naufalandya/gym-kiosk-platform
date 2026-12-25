package id.gymops.kiosk.scanner

object MatchPolicy {
    const val ACCEPT_THRESHOLD = 80
    const val REVIEW_THRESHOLD = 60

    fun classify(score: Int): MatchClassification = when {
        score >= ACCEPT_THRESHOLD -> MatchClassification.ACCEPT
        score >= REVIEW_THRESHOLD -> MatchClassification.REVIEW
        else -> MatchClassification.REJECT
    }
}

enum class MatchClassification { ACCEPT, REVIEW, REJECT }
