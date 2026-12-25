package id.gymops.kiosk

sealed interface KioskState {
    data class Starting(val message: String = "Menyiapkan scanner…") : KioskState

    data class Ready(
        val deviceName: String,
        val instruction: String = "Tempelkan jari pada scanner",
    ) : KioskState

    data class Scanning(val message: String = "Membaca fingerprint…") : KioskState
    data class Evaluating(val message: String = "Memeriksa akses membership…") : KioskState

    data class Granted(
        val displayName: String,
        val membershipLabel: String,
    ) : KioskState

    data class Denied(
        val safeMessage: String,
        val supportCode: String,
    ) : KioskState

    data class Retry(
        val title: String,
        val instruction: String,
    ) : KioskState

    data class Assistance(
        val title: String,
        val instruction: String,
    ) : KioskState
}

