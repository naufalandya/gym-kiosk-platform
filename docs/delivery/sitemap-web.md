# Sitemap Web GymOps

Sitemap ini memisahkan kebutuhan operasional per role. Menu yang tidak memiliki izin tidak dirender dan endpoint tetap memverifikasi role serta scope cabang.

## Superadmin

```text
Pusat Kendali
├── Ikhtisar global
├── Cabang dan region
├── Member
│   ├── Direktori
│   ├── Registrasi
│   ├── Profil 360°
│   └── Lifecycle membership
├── Cash
│   ├── Menunggu konfirmasi
│   ├── Riwayat konfirmasi
│   └── Reversal dan approval
├── Kehadiran
│   ├── Live attendance
│   ├── Riwayat visit
│   └── Koreksi
├── Retensi
│   ├── Cohort
│   ├── At-risk queue
│   └── Reactivation
├── Operasional
│   ├── Kelas
│   ├── Trainer
│   ├── Shift
│   ├── Fasilitas
│   └── Insiden
├── Analytics
└── Sistem
    ├── Role dan permission
    ├── Device fingerprint
    ├── Audit log
    └── Policy
```

## Admin multi-cabang / area manager

- Ikhtisar cabang dalam scope.
- Perbandingan cabang dan kapasitas.
- Member dari cabang dalam scope.
- Antrean cash dan approval sesuai limit.
- Kehadiran, retensi, kelas, staf, dan insiden per cabang.
- Export terbatas pada scope yang ditugaskan.

## Admin cabang

- Dashboard operasional cabang.
- Direktori dan registrasi member.
- Konfirmasi cash serta serah-terima kas.
- Check-in, koreksi kehadiran, kelas, staf, alat, dan insiden.
- Laporan cabang tanpa akses data cabang lain.

## Front desk

- Pencarian member cepat.
- Registrasi dibantu.
- Konfirmasi cash.
- Enrollment fingerprint dengan consent.
- Check-in manual/fallback.
- Booking kelas dan tiket bantuan.

## Trainer

- Jadwal dan roster kelas sendiri.
- Kehadiran peserta.
- Catatan latihan yang diizinkan.
- Tidak dapat mengakses cash, konfigurasi, atau kontak lengkap tanpa izin.

## Member

- Registrasi dan login.
- Profil, consent, dan membership.
- Status cash yang perlu diselesaikan di cabang.
- QR/fallback akses bila tersedia.
- Jadwal, booking, riwayat kunjungan, dan notifikasi.

## Route fase 1 yang sudah berjalan

| Route | Fungsi | Status |
|---|---|---|
| `/` | Dashboard multi-cabang dan antrean cash | Berjalan |
| `/members` | Direktori, pencarian, registrasi, aktivasi cash | Berjalan |

Route berikutnya yang diprioritaskan: `/attendance`, `/members/:id`, `/cash`, `/retention`, dan `/settings/branches`.
