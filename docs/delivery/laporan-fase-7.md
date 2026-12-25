# Laporan Fase 7 — Consent dan Document Versioning

Tanggal verifikasi: 15 September 2026.

## Ringkasan

Fase ini menambahkan katalog dokumen consent/waiver yang berversi dan pencatatan
persetujuan member. Karena member belum memiliki portal, consent direkam oleh
staf secara assisted. Perubahan versi dokumen menandai consent lama sebagai perlu
re-consent tanpa menghapus histori.

## Objek

- **Document**: dokumen berversi dengan `code`, `version`, `title`, `category`,
  `body`, `required`, `checksum` (SHA-256 isi), dan `active`.
- **ConsentRecord**: catatan append-only berisi member, kode & versi dokumen,
  metode, checksum, actor assisted, dan waktu.

## Perilaku

- Katalog default diseed saat startup bila kosong: `terms`, `waiver`,
  `biometric-consent`.
- Publikasi dokumen dengan kode yang sudah ada membuat versi berikutnya; versi
  lama tetap tersimpan.
- Consent direkam terhadap versi terbaru yang aktif dan menyimpan checksum saat
  itu.
- Status consent per member dihitung: `CONSENTED` (versi cocok), `SUPERSEDED`
  (versi lebih lama dari dokumen aktif), atau `OUTSTANDING` (belum ada).
- Hanya superadmin yang mengelola dokumen; consent direkam oleh superadmin, area
  manager, admin cabang, dan front desk (bukan trainer).
- Setiap pencatatan consent menghasilkan audit `consent.recorded`.

## Endpoint

| Method | Endpoint | Fungsi |
|---|---|---|
| `GET` | `/api/v1/documents` | Daftar dokumen (versi terbaru per kode) |
| `POST` | `/api/v1/documents` | Publikasikan dokumen/versi baru (superadmin) |
| `PATCH` | `/api/v1/documents/{code}` | Aktif/nonaktifkan dokumen (superadmin) |
| `GET` | `/api/v1/members/{id}/consents` | Status consent member |
| `POST` | `/api/v1/members/{id}/consents` | Rekam consent member (assisted) |

## Perubahan data

- Entity `Document` dan `ConsentRecord` baru dengan metode `Store`
  `ListDocuments`, `GetLatestDocument`, `PutDocumentVersion`,
  `ListConsentsByMember`, dan `PutConsent` (consent + audit satu transaksi).
- Migrasi `006_consent_documents.sql` membuat tabel `documents` (PK `code`,
  `version`) dan `consent_records`.

## Antarmuka web

- Halaman **Dokumen** (superadmin): daftar dokumen, publikasi baru, versi baru,
  dan aktif/nonaktif.
- Panel **Consent & dokumen** pada halaman member menampilkan status per dokumen
  dengan tombol rekam consent untuk yang belum atau perlu ulang.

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

Hasil: Go build/vet/test lulus termasuk uji versioning consent (record,
supersede, re-consent, larangan trainer, larangan publish non-superadmin). Web
test dan Vite build lulus.

## Smoke test HTTP

1. Tiga dokumen default ter-seed; seluruh status member `OUTSTANDING`.
2. Rekam consent `waiver` → status `CONSENTED` v1.
3. Publikasi `waiver` v2 → status member menjadi `SUPERSEDED`.
4. Rekam ulang → `CONSENTED` v2.
5. Front desk mempublikasikan dokumen ditolak `403`.
6. Front desk merekam consent berhasil `201`.

## Batasan dan langkah berikutnya

- Belum ada upload berkas dokumen (hanya isi teks/ringkasan) dan pemindaian
  malware seperti disebut blueprint.
- Blokir enrollment fingerprint saat consent biometrik kedaluwarsa akan
  diintegrasikan pada milestone fingerprint.
- Belum ada bahasa/lokalisasi dan effective date terpisah per versi.
- Belum ada integration test terhadap PostgreSQL nyata pada CI.
