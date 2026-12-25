# Laporan Fase 4 — Membership Lifecycle

Tanggal verifikasi: 15 September 2026.

## Ringkasan

Fase ini melengkapi siklus hidup membership: perpanjangan, pembekuan dan
pencairan, pembatalan, reaktivasi, serta expiry otomatis dengan masa tenggang.
Setiap transisi memerlukan alasan dan tercatat pada audit trail sehingga muncul
di timeline member. Aksi dijalankan oleh admin/staf melalui halaman member.

## Aturan transisi

| Aksi | Status awal yang diizinkan | Efek |
|---|---|---|
| Perpanjang (renew) | `ACTIVE`, `EXPIRED` | Set masa berlaku baru, status `ACTIVE` |
| Bekukan (freeze) | `ACTIVE` | Status `FROZEN`, masa berlaku +N hari |
| Cairkan (unfreeze) | `FROZEN` | Status `ACTIVE`, sisa hari beku dikembalikan |
| Batalkan (cancel) | selain `CANCELLED`/`PENDING_CASH` | Status `CANCELLED` |
| Aktifkan kembali (reactivate) | `CANCELLED` | Status `ACTIVE`, masa berlaku baru |

- `EXPIRED` merupakan status turunan yang dihitung saat baca ketika masa berlaku
  terlewat; masa tenggang `MembershipGracePeriod` (7 hari) menandai `inGrace`.
- Pembekuan dibatasi maksimum `MaxFreezeDays` (180 hari).
- Alasan wajib pada semua transisi; tercatat pada audit event.
- Perpanjang, freeze, unfreeze, dan reaktivasi dapat dilakukan superadmin, area
  manager, admin cabang, dan front desk. Pembatalan tidak termasuk front desk.

## Endpoint

| Method | Endpoint | Fungsi |
|---|---|---|
| `POST` | `/api/v1/members/{id}/membership/renew` | Perpanjang membership |
| `POST` | `/api/v1/members/{id}/membership/freeze` | Bekukan membership |
| `POST` | `/api/v1/members/{id}/membership/unfreeze` | Cairkan pembekuan |
| `POST` | `/api/v1/members/{id}/membership/cancel` | Batalkan membership |
| `POST` | `/api/v1/members/{id}/membership/reactivate` | Aktifkan kembali |

Semua endpoint memerlukan session valid, header `X-CSRF-Token`, dan scope cabang
yang sesuai. Respons mengembalikan member dengan status membership terbaru.

## Perubahan data

- `Membership` memperoleh `frozenAt`, `freezeEndsOn`, `cancelledAt`, dan
  `inGrace` (turunan). Migrasi `003_membership_lifecycle.sql` menambah kolom
  `frozen_at`, `freeze_ends_on`, dan `cancelled_at`.
- `Store` memperoleh `SaveMemberWithAudit` yang menyimpan perubahan member dan
  audit event dalam satu transaksi.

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

Hasil: Go build/vet/test lulus (termasuk uji freeze/unfreeze, expiry+grace, serta
alur cancel/reactivate dengan audit). Web test dan Vite build lulus.

## Smoke test HTTP

Skenario yang berhasil pada store in-memory:

1. Freeze 14 hari memindahkan status ke `FROZEN` dan memperpanjang masa berlaku.
2. Unfreeze mengembalikan sisa hari beku dan status kembali `ACTIVE`.
3. Renew menetapkan masa berlaku baru.
4. Cancel memindahkan status ke `CANCELLED`.
5. Freeze atas membership `CANCELLED` ditolak `409`.
6. Reactivate memulihkan status `ACTIVE`.
7. Freeze tanpa alasan ditolak `400`.
8. Front desk ditolak `403` saat cancel, namun dapat melakukan renew.
9. Timeline member menampilkan seluruh transisi sebagai audit event.

## Batasan dan langkah berikutnya

- Renewal belum membuat catatan cash formal; nomor kuitansi hanya disimpan pada
  metadata audit. Integrasi dengan pembayaran cash dapat menyusul.
- Expiry dihitung saat baca; belum ada job terjadwal untuk notifikasi mendekati
  expiry atau akhir masa tenggang.
- Freeze belum membatasi kuota/jumlah pembekuan per periode.
- Belum ada integration test terhadap PostgreSQL nyata pada CI.
