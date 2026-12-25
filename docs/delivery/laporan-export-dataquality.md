# Laporan — Export dan Data-Quality Monitoring (Milestone 5)

Tanggal verifikasi: 16 September 2026.

## Ringkasan

Menambahkan export data CSV dan monitoring kualitas data agar admin dapat menarik
data keluar dan memantau isu operasional. Read-only, menghormati scope cabang.

## Export CSV

`GET /api/v1/exports?dataset=members|cash|visits&branch_id=` mengembalikan CSV
(`text/csv`, `Content-Disposition: attachment`). Dataset:

- **members**: nomor, nama, kontak, cabang, status, membership, paket, tanggal.
- **cash**: konfirmasi cash termasuk penanda reversal.
- **visits**: check-in valid per cabang.

Baris difilter ke cabang yang dapat diakses actor. Diakses superadmin, area
manager, dan admin cabang.

## Data-quality monitoring

`GET /api/v1/data-quality?branch_id=` memindai member dalam scope dan melaporkan
isu berkategori dengan hitungan dan contoh member:

- `expiring-soon` — membership aktif berakhir dalam 7 hari (WARN)
- `in-grace` — membership dalam masa tenggang (WARN)
- `pending-cash-stale` — menunggu cash > 3 hari (WARN)
- `consent-outstanding` — consent wajib belum lengkap (WARN)
- `cash-no-receipt` — konfirmasi cash tanpa nomor kuitansi (INFO)
- `no-email` — member tanpa email (INFO)

## Antarmuka web

Halaman **Laporan**: panel export (unduh CSV per dataset) dan panel kualitas data
(daftar isu dengan hitungan; nol ditandai hijau). Mengikuti filter cabang global.

## Verifikasi

- Go `build/vet/test` lulus; unit test menutup deteksi isu (no-email,
  expiring-soon, pending-cash-stale), export baris, dataset tak dikenal, dan
  guard role.
- Web TypeScript check dan Vite build lulus.
- Smoke test HTTP: data-quality memindai 5 member seed (consent-outstanding 5);
  export members/cash menghasilkan CSV berheader; dataset tak dikenal `400`.

## Batasan dan langkah berikutnya

- Export terjadwal otomatis (pengiriman berkala) belum ada; endpoint export
  menjadi fondasinya dan dapat dijadwalkan oleh mekanisme routine/cron kelak.
- Data-quality memindai per member (biaya bertambah pada volume besar); perlu
  agregasi query saat skala tumbuh.
- Belum ada ekspor format lain (XLSX) atau kompresi.
