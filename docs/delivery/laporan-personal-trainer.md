# Laporan — Trainer dan Paket PT (Milestone 5)

Tanggal verifikasi: 16 September 2026.

## Ringkasan

Menambahkan katalog paket personal training dan penjadwalan sesi PT yang
menghubungkan member dengan trainer (akun staf berperan `TRAINER`) pada waktu
tertentu, dengan siklus status. Dikerjakan pada berkas terpisah.

## Objek

- **PTPackage**: `code`, `name`, `sessions`, `priceIdr`, `active` (katalog).
- **PTSession**: member, trainer, cabang, paket opsional, `startsAt`/`endsAt`,
  `status` (`SCHEDULED`/`COMPLETED`/`CANCELLED`/`NO_SHOW`), catatan.

## Perilaku

- Katalog PT default diseed saat startup bila kosong (`PT_5`, `PT_10`, `PT_20`).
- Paket dikelola superadmin; dapat dinonaktifkan tanpa dihapus.
- Sesi dibuat oleh superadmin, area manager, admin cabang, dan front desk dalam
  scope cabangnya. `trainerId` divalidasi ke akun aktif berperan `TRAINER`;
  member dan paket diverifikasi di backend.
- Trainer pemilik sesi dapat mengubah status (selesai/no-show/batal) dan catatan,
  namun tidak menjadwal ulang.
- Waktu selesai wajib setelah waktu mulai.

## Endpoint

| Method | Endpoint | Fungsi |
|---|---|---|
| `GET/POST` | `/api/v1/pt-packages` | Katalog paket PT (POST superadmin) |
| `PATCH` | `/api/v1/pt-packages/{code}` | Ubah/nonaktifkan paket |
| `GET/POST` | `/api/v1/pt-sessions` | Sesi PT sesuai scope; buat sesi |
| `PATCH` | `/api/v1/pt-sessions/{id}` | Ubah status/jadwal sesi |
| `GET` | `/api/v1/trainers` | Trainer aktif yang dapat dijadwalkan |

## Model & persistence

Migrasi `010_personal_training.sql` membuat tabel `pt_packages` dan
`pt_sessions`. Tersedia pada memory store dan PostgreSQL store.

## Antarmuka web

Halaman **Personal Trainer**: navigasi mingguan, sesi dikelompokkan per hari
(waktu, member, trainer, paket, status), aksi selesai/no-show/batal, dan dialog
penjadwalan dengan pencarian member, pemilih trainer, dan paket. Superadmin
memperoleh panel katalog paket PT pada halaman yang sama.

## Verifikasi

- Go `build/vet/test` lulus; unit test menutup katalog (role, duplikat, sesi
  invalid), pembuatan sesi, kepemilikan trainer, dan pembatasan reschedule.
- Web TypeScript check dan Vite build lulus.
- Smoke test HTTP: paket ter-seed, daftar trainer, buat sesi (nama member/
  trainer/paket terisi), `trainerId` tak dikenal `400`, akun non-trainer `400`,
  penyelesaian sesi menjadi `COMPLETED`.

## Batasan dan langkah berikutnya

- Belum ada pelacakan kuota sesi terpakai vs paket yang dibeli member.
- Belum ada deteksi bentrok jadwal trainer maupun ketersediaan.
- Belum terhubung ke pembayaran paket PT (cash confirmation terpisah).
