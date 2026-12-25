# Blueprint Produk Gym Multi-Cabang

Dokumentasi ini adalah pedoman produk untuk membangun platform operasional gym multi-cabang seperti jaringan gym modern. Produk utama berbasis web untuk member dan seluruh level admin. Android tahap awal dipakai khusus sebagai kiosk fingerprint di cabang.

> Status pekerjaan terbaru dapat dilihat di [PROGRESS.md](PROGRESS.md).

## Tujuan utama

- Satu identitas member dapat digunakan di satu atau banyak cabang sesuai paket.
- Status member, tanggal mulai, masa berlaku, pembayaran, freeze, dan kunjungan tercatat jelas.
- Staf front desk dapat melayani registrasi, aktivasi, check-in, dan masalah member dengan cepat.
- Admin cabang dapat mengelola operasional, staf, kelas, kapasitas, dan performa cabangnya.
- Superadmin dapat mengendalikan seluruh cabang, kebijakan global, akses, audit, dan analytics.
- Manajemen memperoleh metrik pertumbuhan, pendapatan, kehadiran, retensi, churn, dan utilisasi.

## Peta dokumentasi

### Fondasi produk

- [Visi dan ruang lingkup](00-visi-dan-ruang-lingkup.md)
- [Persona dan peran](01-persona-dan-peran.md)
- [Matriks hak akses](02-matriks-hak-akses.md)
- [Istilah dan status](03-istilah-dan-status.md)
- [Aturan bisnis lintas modul](04-aturan-bisnis.md)

### Member dan membership

- [Registrasi dan onboarding](member/registrasi-dan-onboarding.md)
- [Profil dan bio member](member/profil-dan-bio.md)
- [Lifecycle dan status member](member/lifecycle-dan-status.md)
- [Paket membership](member/paket-membership.md)
- [Freeze, pembatalan, dan reaktivasi](member/freeze-batal-reaktivasi.md)
- [Consent, waiver, dan dokumen](member/consent-waiver-dokumen.md)

### Operasional gym

- [Manajemen multi-cabang](operasional/manajemen-multi-cabang.md)
- [Check-in dan kehadiran](operasional/checkin-dan-kehadiran.md)
- [Kelas dan booking](operasional/kelas-dan-booking.md)
- [Personal trainer](operasional/personal-trainer.md)
- [Staf dan shift](operasional/staf-dan-shift.md)
- [Fasilitas dan alat](operasional/fasilitas-dan-alat.md)
- [Insiden dan layanan member](operasional/insiden-dan-layanan.md)

### Komersial

- [Konfirmasi pembayaran cash](komersial/billing-dan-pembayaran.md)
- [Promosi, voucher, dan referral](komersial/promosi-voucher-referral.md)
- [Lead dan sales funnel](komersial/lead-dan-sales-funnel.md)
- [Produk tambahan dan POS](komersial/produk-tambahan-dan-pos.md)

### Dashboard per pengguna

- [Konsol superadmin](admin/konsol-superadmin.md)
- [Dashboard admin multi-cabang](admin/dashboard-admin-multi-cabang.md)
- [Dashboard admin cabang](admin/dashboard-admin-cabang.md)
- [Workspace front desk](admin/workspace-front-desk.md)
- [Workspace trainer](admin/workspace-trainer.md)
- [Portal web member](admin/portal-web-member.md)

### Analytics

- [Dashboard eksekutif](analytics/dashboard-eksekutif.md)
- [Kehadiran dan kapasitas](analytics/kehadiran-dan-kapasitas.md)
- [Retensi dan churn](analytics/retensi-dan-churn.md)
- [Pendapatan dan keuangan](analytics/pendapatan-dan-keuangan.md)
- [Produk dan engagement](analytics/produk-dan-engagement.md)

### Sistem dan delivery

- [Arsitektur sistem](teknis/arsitektur-sistem.md)
- [Model domain dan data](teknis/model-domain-dan-data.md)
- [Kontrak API dan event](teknis/kontrak-api-dan-event.md)
- [Offline, sinkronisasi, dan QR](teknis/offline-sinkronisasi-dan-qr.md)
- [Android kiosk fingerprint](teknis/android-kiosk-fingerprint.md)
- [Keamanan dan privasi](teknis/keamanan-dan-privasi.md)
- [Audit dan observability](teknis/audit-dan-observability.md)
- [Notifikasi dan komunikasi](teknis/notifikasi-dan-komunikasi.md)
- [Roadmap implementasi](delivery/roadmap-implementasi.md)
- [Acceptance criteria](delivery/acceptance-criteria.md)
- [Backlog lanjutan](delivery/backlog-lanjutan.md)
- [Stack teknis fase 1](delivery/stack-teknis.md)
- [Sitemap web per role](delivery/sitemap-web.md)
- [Design system web](delivery/design-system-web.md)
- [Laporan fase 1](delivery/laporan-fase-1.md)
- [Laporan fase 2](delivery/laporan-fase-2.md)
- [Laporan fase 3](delivery/laporan-fase-3.md)
- [Laporan fase 4](delivery/laporan-fase-4.md)
- [Laporan fase 5](delivery/laporan-fase-5.md)
- [Laporan fase 6](delivery/laporan-fase-6.md)
- [Laporan fase 7](delivery/laporan-fase-7.md)
- [Laporan fase 8](delivery/laporan-fase-8.md)
- [Kontrak OpenAPI](delivery/openapi.yaml)
- [Laporan analitik operasional](delivery/laporan-analitik.md)
- [Laporan staf dan shift](delivery/laporan-shift.md)
- [Laporan trainer dan paket PT](delivery/laporan-personal-trainer.md)
- [Laporan kelas dan booking](delivery/laporan-kelas.md)
- [Laporan export dan data-quality](delivery/laporan-export-dataquality.md)

### Discovery fase awal

- [Ringkasan fase 0](discovery/00-ringkasan-fase-0.md)
- [Asumsi produk awal](discovery/01-asumsi-produk-awal.md)
- [Katalog paket awal](discovery/02-katalog-paket-awal.md)
- [Role dan approval awal](discovery/03-role-dan-approval-awal.md)
- [Keputusan pembayaran cash](discovery/04-shortlist-payment-provider.md)
- [Shortlist perangkat fingerprint](discovery/05-shortlist-fingerprint.md)
- [Threat model biometrik](discovery/06-threat-model-biometrik.md)
- [Rencana uji POC](discovery/07-rencana-uji-poc.md)
- [Decision log](discovery/08-decision-log.md)
- [Laporan verifikasi fase awal](discovery/09-laporan-verifikasi.md)
- [Metodologi threshold matching](discovery/10-metodologi-threshold-matching.md)

## Produk yang disarankan

| Surface | Pengguna | Fokus |
|---|---|---|
| Web Member Portal | Member/prospek | daftar, pilih paket, booking, profil, kunjungan, status cash |
| Web Staff Portal | Front desk/trainer | verifikasi, kelas, member lookup, operasi cabang |
| Web Admin Cabang | Branch manager/ops | operasional harian, staf, jadwal, laporan cabang |
| Web Admin Multi-Cabang | Area manager/owner | perbandingan cabang, konfigurasi regional, approvals |
| Web Superadmin | HQ/platform admin | tenant, kebijakan global, audit, integrasi, keamanan |
| Android Fingerprint Kiosk | Member di lokasi | identifikasi biometrik, validasi akses, check-in, fallback |
| Backend & Analytics | Semua surface | sumber data terpusat, rules engine, event, reporting |

## Prinsip dokumentasi

1. `Member`, `Membership`, dan `CashConfirmation` adalah objek berbeda.
2. Semua perubahan penting memiliki actor, timestamp, alasan, dan audit trail.
3. Cabang asal tidak selalu sama dengan cabang kunjungan.
4. Hak akses mengikuti scope: global, grup cabang, cabang, atau data milik sendiri.
5. Analytics memakai definisi metrik yang konsisten dan dapat ditelusuri ke data mentah.
6. Status tidak dihapus untuk “memperbaiki” riwayat; gunakan koreksi dan reversal.
