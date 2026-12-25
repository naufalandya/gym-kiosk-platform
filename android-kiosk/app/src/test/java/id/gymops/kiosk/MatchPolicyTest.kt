package id.gymops.kiosk

import id.gymops.kiosk.scanner.MatchClassification
import id.gymops.kiosk.scanner.MatchPolicy
import org.junit.Assert.assertEquals
import org.junit.Test

class MatchPolicyTest {
    @Test
    fun thresholdBoundariesAreDeterministic() {
        assertEquals(MatchClassification.REJECT, MatchPolicy.classify(59))
        assertEquals(MatchClassification.REVIEW, MatchPolicy.classify(60))
        assertEquals(MatchClassification.REVIEW, MatchPolicy.classify(79))
        assertEquals(MatchClassification.ACCEPT, MatchPolicy.classify(80))
        assertEquals(MatchClassification.ACCEPT, MatchPolicy.classify(100))
    }
}
