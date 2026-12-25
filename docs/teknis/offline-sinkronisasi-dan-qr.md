# Offline, Sinkronisasi, dan Fallback Akses

## Tujuan

Cabang tetap dapat memproses check-in secara terbatas saat koneksi backend terganggu tanpa menjadikan kiosk sebagai sumber kebenaran permanen.

## Cache entitlement

Backend mengirim snapshot terenkripsi yang hanya berisi data minimum: biometric subject reference, eligibility ringkas, expiry cache, branch scope, dan policy version. Jangan menyimpan profil lengkap, raw fingerprint, financial detail, atau catatan sensitif.

## Policy offline

- Maksimum umur cache, misalnya beberapa jam dan dapat dikonfigurasi.
- Membership yang hampir berakhir, suspended, banned, atau high-risk dapat fail closed.
- Cabang/device tertentu dapat menonaktifkan offline grant.
- Setiap hasil ditandai `OFFLINE_PROVISIONAL`.
- Occupancy hard limit tidak dapat dijamin sempurna saat beberapa device terpisah offline.

## Event queue

Setiap scan memiliki UUID, occurred-at dari device, monotonic sequence, dan signed device identity. Queue lokal terenkripsi. Retry memakai backoff dan server melakukan deduplikasi.

## Conflict

Jika akses provisional kemudian ternyata tidak eligible, visit tidak dihapus. Tandai reconciliation outcome, alasan, dampak, dan follow-up. Sistem tidak menghukum member secara otomatis bila kesalahan berasal dari cache/system.

## Clock dan device health

Sinkronkan waktu, pantau drift, simpan server-received time, last online, cache version, queue depth, storage, sensor health, dan app version. Drift besar memblokir offline mode.

## Fallback non-fingerprint

Front desk dapat memakai member lookup + foto/identitas, OTP, atau QR sementara. QR bersifat short-lived, signed, single/restricted use, dan tidak menjadi screenshot credential jangka panjang.

## Recovery test

- Internet terputus saat scan.
- App restart saat queue belum terkirim.
- Event terkirim dua kali.
- Device clock salah.
- Cache expired.
- Member suspended setelah cache dibuat.
- Device credential revoked.

