package id.gymops.kiosk

import org.junit.Assert.assertEquals
import org.junit.Test

class KioskStateTest {
    @Test
    fun grantedStateOnlyContainsDisplaySafeMemberData() {
        val state = KioskState.Granted(
            displayName = "Andi",
            membershipLabel = "All Club · Aktif",
        )

        assertEquals("Andi", state.displayName)
        assertEquals("All Club · Aktif", state.membershipLabel)
    }

    @Test
    fun deniedStateUsesSupportCodeInsteadOfSensitiveReason() {
        val state = KioskState.Denied(
            safeMessage = "Membership perlu diperbarui",
            supportCode = "A-102",
        )

        assertEquals("Membership perlu diperbarui", state.safeMessage)
        assertEquals("A-102", state.supportCode)
    }
}

