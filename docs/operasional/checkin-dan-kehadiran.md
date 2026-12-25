# Check-in dan Kehadiran

## Kanal check-in tahap awal

- Fingerprint kiosk Android sebagai kanal utama.
- Check-in manual oleh front desk sebagai fallback.
- PIN/QR sementara bila diaktifkan.
- Import dari terminal biometrik melalui webhook bila perangkat mandiri digunakan.

## Validasi akses

Backend mengevaluasi:

- Member ditemukan dengan confidence yang cukup.
- Account/member tidak suspended atau banned.
- Ada membership dan entitlement aktif pada waktu kejadian.
- Cabang dan zone termasuk cakupan paket.
- Cabang sedang buka atau ada after-hours access.
- Tidak melanggar anti-passback/cooldown.
- Kapasitas belum penuh bila hard capacity diterapkan.
- Waiver/consent wajib masih valid.
- Tidak ada blokir outstanding sesuai policy.

## Hasil keputusan

- `GRANTED`: check-in dibuat.
- `GRANTED_WITH_WARNING`: akses diberikan tetapi ada informasi seperti expiry dekat.
- `DENIED`: tampilkan alasan ramah pengguna dan langkah berikutnya.
- `REVIEW_REQUIRED`: matching ambigu atau policy memerlukan staf.
- `OFFLINE_PROVISIONAL`: diterima sementara berdasarkan cache.

## Visit model

Visit menyimpan member, membership yang memberi akses, home branch, visited branch, entry time, exit time, method, kiosk/device, policy result, dan correction status. Check-out dapat berasal dari exit reader, front desk, atau auto-close setelah batas waktu.

## Anti-duplikasi

- Device membuat event UUID/idempotency key.
- Scan dalam cooldown mengembalikan visit aktif yang sama.
- Sinkronisasi offline menggunakan event ID asli.
- Koreksi tidak menghapus event awal.

## Kehadiran kelas

Attendance gym dan attendance kelas adalah data berbeda tetapi dapat ditautkan. Masuk gedung tidak otomatis berarti hadir kelas. Instructor/front desk melakukan class check-in atau sistem menggunakan aturan check-in window.

## Privasi layar kiosk

Tampilkan nama depan/inisial, foto kecil bila dibutuhkan, hasil akses, dan pesan singkat. Jangan tampilkan nomor telepon penuh, nilai tagihan, alasan suspension sensitif, atau riwayat kesehatan.

## Operasional gagal

- Sensor gagal: tiga percobaan lalu tawarkan fallback.
- Tidak ditemukan: arahkan ke front desk, jangan menampilkan kandidat lain.
- Offline: terapkan policy cache dan tandai provisional.
- Device revoked: fail closed dan minta staf memakai terminal lain.
- Backend lambat: batasi retry dan cegah double visit.

