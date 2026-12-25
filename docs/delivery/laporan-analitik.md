# Laporan — Analitik Operasional (Milestone 5)

Tanggal verifikasi: 15 September 2026.

## Ringkasan

Menambahkan dashboard analitik untuk admin cabang dan multi-cabang yang
menyatukan data yang sudah ada (member, membership, konfirmasi cash, dan visit)
menjadi metrik operasional. Read-only dan menghormati scope cabang actor.

Dikerjakan pada berkas terpisah (`internal/gym/analytics.go`,
`internal/httpapi/analytics.go`, komponen web baru) agar tidak berbenturan dengan
pekerjaan attendance yang berjalan paralel.

## Metrik

- **Membership**: total, aktif, menunggu cash, dibekukan, segera berakhir (30 hari).
- **Retensi & churn**: retention rate, churn rate, jumlah berisiko, dan
  distribusi risiko.
- **Revenue**: bulan ini, bulan lalu, dan tren 6 bulan dari konfirmasi cash
  (mengecualikan yang sudah dibatalkan/reversal).
- **Kehadiran**: kunjungan hari ini, pengunjung unik hari ini, dan tren 14 hari
  dari check-in valid.
- **Perbandingan cabang**: aktif, kunjungan hari ini, dan revenue bulan ini per
  cabang (hanya pada tampilan semua cabang).

## Endpoint

| Method | Endpoint | Fungsi |
|---|---|---|
| `GET` | `/api/v1/analytics?branch_id=...` | Ringkasan analitik sesuai scope |

Dapat diakses superadmin, area manager, dan admin cabang. `branch_id` kosong =
seluruh cabang yang dapat diakses actor; perbandingan cabang hanya muncul di
tampilan semua cabang.

## Antarmuka web

Halaman **Analitik**: baris metrik, grafik batang revenue 6 bulan dan kunjungan
14 hari, panel retensi/risiko, serta tabel perbandingan cabang. Mengikuti filter
cabang global pada shell.

## Verifikasi

- Go: `go build/vet/test ./...` lulus.
- Web: TypeScript check dan Vite build lulus.
- Smoke test `/analytics` (seed): total 5, aktif 3, retensi 75%, churn 25%,
  distribusi risiko {HIGH:2, LOW:2, NEW:1}, tren revenue/kunjungan zero-filled,
  perbandingan tiga cabang. Filter `?branch_id=` menghormati scope.

## Batasan dan langkah berikutnya

- Revenue memakai iterasi konfirmasi cash per member (cukup untuk skala saat ini;
  butuh query agregat saat data besar).
- Export terjadwal dan data-quality monitoring belum dikerjakan.
- Definisi churn masih proksi (expired + cancelled dari basis retensi); definisi
  final menunggu kesepakatan metrik.
