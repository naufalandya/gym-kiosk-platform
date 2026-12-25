# Workspace Front Desk

## Desain utama

Workspace dioptimalkan untuk antrean: pencarian cepat, keyboard-friendly, sedikit klik, informasi ringkas, dan permission ketat.

## Queue harian

- Member menunggu verifikasi/enrollment fingerprint.
- Access denied dari kiosk yang memerlukan bantuan.
- Pending cash/transfer verification.
- Kelas akan mulai dan waitlist.
- Guest/trial hari ini.
- Ticket walk-in dan lost & found.

## Quick member lookup

Cari dengan nomor member, nama, telepon masked, atau scan referensi. Hasil menampilkan foto, status akses, home branch, membership expiry, fingerprint state, alert operasional, dan action yang diizinkan.

## Tindakan

- Assisted registration.
- Verifikasi identitas dan kontak.
- Enrollment/re-enrollment fingerprint dengan consent.
- Check-in manual/fallback.
- Terima payment, kirim receipt, dan buka cash shift.
- Booking/cancel kelas sesuai permintaan.
- Buat ticket atau escalate incident.

## Guardrail

- Tidak dapat mengedit tanggal/harga mentah.
- Override, discount, dan koreksi memerlukan reason; limit diterapkan backend.
- Data kesehatan dan alasan suspension sensitif disembunyikan.
- Saat logout/idle, layar mengunci dan data member dibersihkan.
- Semua lookup dan tindakan sensitif diaudit.

