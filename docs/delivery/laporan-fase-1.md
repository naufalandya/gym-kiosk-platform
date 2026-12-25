# Laporan Fase 1 — Foundation Go dan Web

Tanggal verifikasi: 15 September 2026.

## Hasil yang tersedia

- Backend Go modular monolith tanpa dependency eksternal.
- Repository in-memory dengan seed tiga cabang dan lima member.
- Scope cabang untuk superadmin, area manager, admin cabang, front desk, dan trainer.
- Endpoint branch, dashboard, list/detail/register member, serta cash confirmation.
- Aktivasi cash idempotent dan menghasilkan audit event.
- Web React/TypeScript responsif dengan dashboard lintas cabang.
- Direktori member, pencarian, registrasi, dan konfirmasi cash end-to-end.
- Android fingerprint POC tetap terpisah dan belum dihubungkan ke backend.

## Endpoint fase 1

| Method | Endpoint | Fungsi |
|---|---|---|
| `GET` | `/healthz` | Health probe |
| `GET` | `/api/v1/branches` | Cabang sesuai scope |
| `GET` | `/api/v1/dashboard` | Ringkasan global/per cabang |
| `GET` | `/api/v1/members` | Pencarian dan filter cabang |
| `POST` | `/api/v1/members` | Registrasi status `PENDING_CASH` |
| `GET` | `/api/v1/members/{id}` | Detail member |
| `POST` | `/api/v1/members/{id}/cash-confirmations` | Catat cash dan aktivasi |

## Verifikasi otomatis

```powershell
cd server
$env:GOCACHE = (Resolve-Path .gocache).Path
go test ./...
go vet ./...

cd ..\web
pnpm install
pnpm run test
pnpm run build
```

Hasil:

- Go test: lulus pada package domain dan HTTP.
- Go vet: lulus tanpa temuan.
- Web component test: 1 test lulus.
- TypeScript check dan Vite production build: lulus.
- Output web production: `web/dist`.

## Smoke test browser

Skenario yang berhasil:

1. Dashboard mengambil lima member seed dari API Go.
2. Direktori menampilkan status, cabang asal, tanggal aktif, dan fingerprint.
3. Member uji diregistrasikan; jumlah berubah dari 5 menjadi 6 dan status `PENDING_CASH`.
4. Cash Rp350.000 dikonfirmasi dengan nomor kuitansi uji.
5. Member berubah menjadi `ACTIVE`, tanggal aktif terisi, dan antrean cash berkurang.
6. Health endpoint tetap `ok`; API melaporkan enam member, empat aktif, satu pending cash.

Data smoke test hanya hidup di memory dan hilang ketika server dihentikan.

## Batasan dan langkah berikutnya

- Ganti identity header development dengan authentication dan MFA.
- Pilih PostgreSQL, buat schema/migration, dan implement repository persistent.
- Buat OpenAPI serta integration test terhadap database.
- Tambah detail member 360°, riwayat status, consent, dan duplicate detection.
- Tambah cash reversal/approval serta laporan serah-terima kas.
- Hubungkan Android kiosk ke endpoint device/access/visit setelah kontrak API stabil.
