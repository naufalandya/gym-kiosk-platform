# Laporan — Staf dan Shift (Milestone 5)

Tanggal verifikasi: 16 September 2026.

## Ringkasan

Manajemen staf sudah ada sejak fase 3 (akun, role, scope, aktivasi, MFA). Fase
ini menambahkan penjadwalan shift: menugaskan staf ke cabang pada rentang waktu,
dengan scope cabang dan pembatalan. Dikerjakan pada berkas terpisah agar tidak
berbenturan dengan pekerjaan paralel.

## Objek

- **Shift**: `staffId` + `staffName` (denormalisasi), `branchId`, `role`,
  `startsAt`, `endsAt`, `notes`, `status` (`SCHEDULED`/`CANCELLED`), `createdBy`.

## Perilaku

- Superadmin, area manager, dan admin cabang dapat membuat/mengubah shift dalam
  cakupan cabangnya; front desk dan trainer tidak.
- `staffId` divalidasi ke akun staf aktif melalui identity sebelum shift dibuat;
  `staffName` diambil dari akun agar konsisten.
- Waktu selesai wajib setelah waktu mulai.
- Pembatalan memakai status, bukan penghapusan.
- Daftar staf yang dapat dijadwalkan (`/staff/assignable`) disaring ke cakupan
  cabang actor (superadmin melihat semua).

## Endpoint

| Method | Endpoint | Fungsi |
|---|---|---|
| `GET` | `/api/v1/shifts?branch_id=&from=&to=` | Jadwal shift sesuai scope & rentang |
| `POST` | `/api/v1/shifts` | Buat shift |
| `PATCH` | `/api/v1/shifts/{id}` | Ubah/batalkan shift |
| `GET` | `/api/v1/staff/assignable` | Staf aktif yang dapat dijadwalkan |

## Model & persistence

Migrasi `009_shifts.sql` membuat tabel `shifts` dengan index per cabang-waktu dan
per staf. Tersedia pada memory store dan PostgreSQL store.

## Antarmuka web

Halaman **Shift**: navigasi mingguan (minggu lalu / berikutnya / pilih tanggal),
shift dikelompokkan per hari (jam, staf, peran, cabang, catatan), tombol batal,
dan dialog tambah shift dengan pemilih staf dari `/staff/assignable`.

## Verifikasi

- Go `build/vet/test` lulus; unit test menutup pembuatan lintas-scope (403),
  role tidak berwenang (403), rentang waktu invalid (400), list berjendela, dan
  pembatalan.
- Web TypeScript check dan Vite build lulus.
- Smoke test HTTP: buat staf → assignable menampilkannya → buat shift
  (`SCHEDULED`) → staf tidak dikenal `400` → list menampilkan shift → batal
  (`CANCELLED`) → front desk membuat shift `403`.

## Batasan dan langkah berikutnya

- Belum ada deteksi bentrok jadwal atau batas jam kerja.
- Belum terhubung ke kehadiran staf (clock-in) maupun payroll.
- Belum ada tampilan kalender dan ekspor jadwal.
