# Laporan — Kelas, Booking, Waitlist, Attendance (Milestone 5)

Tanggal verifikasi: 16 September 2026.

## Ringkasan

Menambahkan penjadwalan kelas dengan kapasitas, booking member, waitlist
otomatis saat penuh, promosi otomatis ketika slot terbuka, serta pencatatan
kehadiran. Dikerjakan pada berkas terpisah.

## Objek

- **GymClass**: judul, cabang, trainer opsional, kapasitas, waktu, status
  (`SCHEDULED`/`CANCELLED`). `bookedCount`/`waitlistCount` dihitung saat baca.
- **ClassBooking**: member, kelas, status (`BOOKED`/`WAITLISTED`/`CANCELLED`/
  `ATTENDED`/`NO_SHOW`), posisi waitlist.

## Perilaku

- Booking mengisi slot hingga kapasitas; kelebihan menjadi `WAITLISTED` dengan
  posisi urut.
- Satu booking aktif per member per kelas (duplikat ditolak `409`).
- Membatalkan booking yang `BOOKED` mempromosikan waitlist terdepan menjadi
  `BOOKED` secara **transaksional** (lock baris kelas di PostgreSQL).
- Kehadiran ditandai `ATTENDED` atau `NO_SHOW`; kelas yang dibatalkan menolak
  booking baru.
- Kelola kelas & booking: superadmin, area manager, admin cabang, front desk.
  Trainer pemilik kelas dapat menandai kehadiran.

## Endpoint

| Method | Endpoint | Fungsi |
|---|---|---|
| `GET/POST` | `/api/v1/classes` | Daftar/buat kelas |
| `PATCH` | `/api/v1/classes/{id}` | Ubah/batalkan kelas |
| `GET` | `/api/v1/classes/{id}/bookings` | Roster kelas |
| `POST` | `/api/v1/classes/{id}/bookings` | Booking member |
| `PATCH` | `/api/v1/class-bookings/{id}` | Batal (promosi otomatis) / hadir / tidak hadir |

## Model & persistence

Migrasi `011_classes.sql` membuat tabel `classes` dan `class_bookings`. Booking
dan pembatalan memakai transaksi dengan lock baris kelas agar kapasitas dan
waitlist konsisten di bawah konkurensi.

## Antarmuka web

Halaman **Kelas**: navigasi mingguan, kelas per hari dengan kapasitas/waitlist,
dialog tambah kelas, dan dialog roster (tambah peserta via pencarian member,
tandai hadir/tidak hadir, batalkan booking, batalkan kelas).

## Verifikasi

- Go `build/vet/test` lulus; unit test menutup kapasitas→waitlist, promosi saat
  batal, duplikat `409`, kelas batal menolak booking, dan scope role.
- Web TypeScript check dan Vite build lulus.
- Smoke test HTTP: book (BOOKED) → book (WAITLISTED) → duplikat `409` → roster
  1/1 → batal → promosi ke BOOKED → roster 1/0.

## Catatan tambahan

Ditemukan dan diperbaiki bug laten pada `newID` (hanya `UnixNano`, bisa
bertabrakan pada pembuatan cepat di timer beresolusi kasar). Kini memakai
sequence atomik process-wide.

## Batasan dan langkah berikutnya

- Belum ada aturan cutoff booking (mis. tutup H-1 jam) dan batas booking/member.
- Belum ada notifikasi promosi waitlist ke member.
- Belum terhubung ke entitlement paket/booking berbayar.
