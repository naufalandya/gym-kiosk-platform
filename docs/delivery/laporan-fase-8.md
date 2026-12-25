# Laporan Fase 8 — Fingerprint Access dan Attendance

Tanggal verifikasi: 15 September 2026.

## Ringkasan

Fase ini menyambungkan hasil identifikasi dari kiosk Android ke Go backend dan
mencatat kunjungan yang valid. Scanner masih berupa adapter mock karena hardware
vendor belum dipilih, tetapi keputusan membership tidak lagi dibuat di Android.
Backend menjadi satu-satunya sumber keputusan akses.

## Alur yang berjalan

1. Adapter scanner menghasilkan `subjectReference` dan band kualitas match.
2. Android mengirim event unik, identitas perangkat, cabang, waktu, dan referensi
   template ke backend memakai bearer token perangkat.
3. Backend memvalidasi perangkat dan keterikatannya dengan cabang.
4. Backend memeriksa subject biometrik, status member, periode membership,
   entitlement cabang, dan anti-passback lima menit.
5. Keputusan aman dikembalikan ke kiosk. Access yang diterima membuat satu
   `Visit`; pengiriman ulang event yang sama mengembalikan hasil lama.
6. Admin melihat visit tersebut pada halaman **Kehadiran** sesuai scope cabang.

Raw image dan template fingerprint tidak dikirim ke endpoint. Sistem hanya
memakai referensi opaque dari mesin pencocokan.

## Endpoint

| Method | Endpoint | Otorisasi | Fungsi |
|---|---|---|---|
| `POST` | `/api/v1/kiosk/access/evaluate` | Bearer token perangkat | Evaluasi dan catat check-in |
| `GET` | `/api/v1/visits?branch_id=...&limit=...` | Session staf | Daftar kunjungan sesuai scope |
| `POST` | `/api/v1/devices` | Session superadmin + CSRF | Registrasi perangkat; token tampil sekali |

## Model data dan persistence

Migrasi `007_attendance.sql` menambahkan:

- `devices`: identitas kiosk, cabang, hash token, status, dan last seen;
- `biometric_subjects`: pemetaan referensi template ke member tanpa raw image;
- `access_attempts`: semua keputusan diterima/ditolak dan data idempotensi;
- `visits`: hanya check-in yang diberikan akses.

Implementasi tersedia pada memory store dan PostgreSQL store. Migrasi PostgreSQL
belum dijalankan ke database GymOps lokal karena pembuatan role/database baru
merupakan perubahan akses persisten yang masih menunggu persetujuan pemilik.

## Android kiosk

- `HttpAccessGateway` menggunakan koneksi background dengan timeout dan callback
  ke main thread.
- Debug emulator memakai `http://10.0.2.2:8080/api/v1` serta device seed Jakarta
  Selatan.
- Cleartext hanya diizinkan pada build debug; release tetap HTTPS-only dan berisi
  placeholder yang wajib diprovision sebelum rilis.
- Kegagalan jaringan dan respons non-2xx dipetakan ke pesan aman untuk front desk.
- `MockFingerprintScanner` tetap dipakai sampai adapter SDK vendor tersedia.

## Web admin

Halaman **Kehadiran** menampilkan ringkasan check-in hari ini, member unik, kiosk
aktif, dan tabel visit terbaru dengan member, waktu, cabang, sumber, serta
perangkat. Filter cabang global pada shell berlaku pada halaman ini.

## Verifikasi

- Go: `go test ./...` dan `go vet ./...` lulus.
- Test domain mencakup grant, denial membership expired, token salah,
  idempotensi, dan anti-passback.
- Test HTTP membuktikan access event membentuk visit yang dapat dibaca kembali.
- Android: `test`, `lintDebug`, dan `assembleDebug` lulus.
- Web: TypeScript check, Vitest, dan Vite production build lulus.
- Smoke test lokal: Nadia diterima, event identik mengembalikan `visitId` yang
  sama, Dimas yang expired ditolak, dan visit Nadia tampil di halaman Kehadiran.

## Batasan dan fase berikutnya

- Hardware fingerprint fisik, SDK vendor, enrollment 1:N, threshold, liveness,
  dan pengujian FAR/FRR belum dikerjakan.
- Pairing/provisioning perangkat belum mempunyai UI dan secret storage perangkat.
- Enrollment subject biometrik belum disambungkan ke consent dan workflow staf.
- Offline event queue, fallback manual/OTP/QR, koreksi visit, remote revoke,
  version policy, dan device health dashboard belum tersedia.
- PostgreSQL integration test menunggu database/role GymOps yang terisolasi.
