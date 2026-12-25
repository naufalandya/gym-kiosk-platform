# Laporan Fase 6 — Katalog Paket (Product Catalog)

Tanggal verifikasi: 15 September 2026.

## Ringkasan

Fase ini mengganti daftar paket yang sebelumnya di-hardcode di frontend dengan
katalog paket terkelola. Paket kini menjadi data dengan nama, durasi, dan harga
referensi; registrasi, perpanjangan, dan reaktivasi memvalidasi kode paket
terhadap katalog dan menurunkan nama serta menghitung masa berlaku dari durasi.

## Objek

- **Plan**: `code` (identitas), `name`, `durationDays`, `priceIdr`, `active`.

## Perilaku

- Katalog default diseed saat startup bila masih kosong (idempoten), sehingga
  perilaku lama tetap tersedia (`BASIC_1M`, `BASIC_12M`, `ALLCLUB_12M`).
- Registrasi wajib memakai kode paket yang ada dan aktif; nama diturunkan dari
  katalog dan masa berlaku dihitung `startsOn + durationDays` bila tidak diisi.
- Perpanjangan dan reaktivasi memvalidasi kode paket bila diganti; frontend
  menghitung masa berlaku dari durasi paket.
- Konfirmasi cash memakai harga referensi paket sebagai nilai awal nominal.
- Hanya superadmin yang dapat membuat dan mengubah paket; paket dapat
  dinonaktifkan tanpa dihapus.

## Endpoint

| Method | Endpoint | Fungsi |
|---|---|---|
| `GET` | `/api/v1/plans` | Daftar paket (semua staf terautentikasi) |
| `POST` | `/api/v1/plans` | Buat paket (superadmin) |
| `PATCH` | `/api/v1/plans/{planCode}` | Ubah nama, durasi, harga, atau status (superadmin) |

## Perubahan data

- Entity `Plan` baru dengan `Store` `ListPlans`/`GetPlan`/`SavePlan`.
- Migrasi `005_plans.sql` membuat tabel `plans`.
- `RegisterMemberInput` tidak lagi memerlukan `planName`/`expiresOn`; keduanya
  diturunkan/dihitung dari katalog (masih dapat dioverride bila dikirim).

## Antarmuka web

- Halaman **Paket** (superadmin): daftar paket, tambah, ubah, dan aktif/nonaktif.
- Dialog registrasi, perpanjangan, dan reaktivasi memilih paket dari katalog dan
  menampilkan masa berlaku yang dihitung otomatis.
- Nominal konfirmasi cash terisi otomatis dari harga referensi paket member.

## Verifikasi otomatis

```powershell
cd server
$env:GOCACHE = (Resolve-Path .gocache).Path
go build ./...
go vet ./...
go test ./...

cd ..\web
pnpm install
pnpm run test
pnpm run build
```

Hasil: Go build/vet/test lulus termasuk uji katalog (validasi role, paket
duplikat, registrasi memakai durasi paket, penolakan paket tidak aktif). Web test
dan Vite build lulus.

## Smoke test HTTP

1. Tiga paket default ter-seed.
2. Superadmin membuat paket `STUDENT_3M` (90 hari).
3. Registrasi dengan `STUDENT_3M` tanpa mengirim masa berlaku menghasilkan nama
   dari katalog dan masa berlaku +90 hari.
4. Registrasi dengan kode paket tidak dikenal ditolak `400`.
5. Menonaktifkan paket lalu registrasi dengan paket itu ditolak `400`.
6. Front desk membuat paket ditolak `403`.

## Batasan dan langkah berikutnya

- Harga masih referensi tunggal; price book bertingkat (promo, cabang) belum ada.
- Belum ada pembatasan paket per cabang; katalog masih global.
- Aturan paket bisnis nyata masih perlu difinalisasi bersama owner.
- Belum ada integration test terhadap PostgreSQL nyata pada CI.
