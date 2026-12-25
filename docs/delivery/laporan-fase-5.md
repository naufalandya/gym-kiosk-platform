# Laporan Fase 5 — Cash Reversal dan Approval

Tanggal verifikasi: 15 September 2026.

## Ringkasan

Fase ini menutup sisi transaksional Milestone 3 dengan pembatalan (reversal)
konfirmasi cash yang bersifat append-only dan memerlukan persetujuan approver.
Sekaligus memperkenalkan kerangka approval request yang dapat diperluas untuk
tindakan sensitif lain.

## Prinsip (sesuai blueprint komersial)

- Konfirmasi cash tidak dihapus atau diedit; reversal adalah koreksi append-only.
- Reversal wajib disertai alasan dan melewati persetujuan.
- Status membership tidak diubah diam-diam oleh reversal; perubahan membership
  tetap melalui aksi lifecycle terpisah.

## Alur

1. Staf penerima cash (superadmin, area manager, admin cabang, front desk)
   mengajukan pembatalan atas satu konfirmasi dengan alasan.
2. Pengajuan berstatus `PENDING`; hanya satu pengajuan aktif per konfirmasi.
3. Approver (superadmin, area manager, admin cabang) menyetujui atau menolak.
4. Pengaju tidak dapat menyetujui pengajuannya sendiri (separation of duties).
5. Saat disetujui, konfirmasi ditandai reversed dan audit `cash.reversed` dicatat
   dalam satu transaksi.

## Endpoint

| Method | Endpoint | Fungsi |
|---|---|---|
| `POST` | `/api/v1/members/{id}/cash-reversals` | Ajukan pembatalan konfirmasi cash |
| `GET` | `/api/v1/approvals?status=` | Daftar pengajuan (scoped, filter status) |
| `POST` | `/api/v1/approvals/{id}/approve` | Setujui pengajuan |
| `POST` | `/api/v1/approvals/{id}/reject` | Tolak pengajuan (alasan wajib) |

Semua memerlukan session, `X-CSRF-Token`, dan scope cabang yang sesuai.

## Perubahan data

- `CashConfirmation` memperoleh `reversedAt`, `reversedBy`, `reversalReason`.
- Entity `ApprovalRequest` baru dengan status `PENDING`/`APPROVED`/`REJECTED`,
  tipe `cash.reversal`, dan metadata.
- `Store` memperoleh `GetCashConfirmationByID`, CRUD approval request, serta
  `ApplyCashReversal` (transaksi: update request + tandai konfirmasi + audit).
- Migrasi `004_cash_reversal_approvals.sql` menambah kolom reversal pada
  `cash_confirmations` dan membuat tabel `approval_requests`.

## Antarmuka web

- Riwayat cash pada halaman member menampilkan status "Dibatalkan" beserta alasan,
  dan tombol "Ajukan batal" untuk konfirmasi yang belum dibatalkan.
- Halaman **Persetujuan** (superadmin, area manager, admin cabang) menampilkan
  pengajuan dengan filter status serta aksi setujui/tolak; pengaju sendiri
  ditandai dan tidak dapat memutuskan.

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

Hasil: Go build/vet/test lulus, termasuk uji reversal (approval wajib, konfirmasi
tereversed, audit tercatat) dan larangan self-approval. Web test dan build lulus.

## Smoke test HTTP

1. Front desk mengajukan pembatalan → status `PENDING`.
2. Pengajuan kedua atas konfirmasi sama ditolak `409`.
3. Front desk menyetujui sendiri ditolak `403`.
4. Superadmin menyetujui → status `APPROVED`.
5. Menyetujui ulang pengajuan yang sudah diputuskan ditolak `409`.
6. Konfirmasi cash memperoleh `reversedAt`.
7. Timeline member menampilkan "Pembayaran cash dibatalkan".

## Batasan dan langkah berikutnya

- Approval framework baru mendukung tipe `cash.reversal`; tipe lain menyusul.
- Reversal belum otomatis meninjau dampak pada check-in yang sudah terjadi;
  kasus demikian perlu ditandai untuk review manual.
- Notifikasi pengajuan/keputusan belum ada.
- Belum ada integration test terhadap PostgreSQL nyata pada CI.
