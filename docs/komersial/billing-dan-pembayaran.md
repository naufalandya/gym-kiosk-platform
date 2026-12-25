# Konfirmasi Cash dan Aktivasi

## Prinsip

Sistem bukan payment processor. Uang diterima secara tunai di cabang, lalu staf berwenang mengonfirmasi penerimaan. Konfirmasi tersebut menjalankan transisi membership secara terkontrol.

## Objek

- **Membership Order**: paket, periode, harga referensi, dan status yang akan diaktifkan.
- **Cash Confirmation**: bukti operasional bahwa cash diterima.
- **Cash Reversal**: koreksi append-only atas konfirmasi yang salah.
- **Cash Shift Summary**: rekap opsional per staf/cabang, bukan sistem akuntansi lengkap.

## Alur aktivasi

1. Registrasi/member memilih paket.
2. Membership dibuat sebagai `PENDING_CASH`.
3. Front desk menerima cash.
4. Staf membuka profil dan memilih “Konfirmasi cash”.
5. Backend memeriksa role, branch scope, idempotency key, serta status membership.
6. Cash confirmation dan audit event dibuat.
7. Membership menjadi `ACTIVE` bila tanggal mulai sudah tiba atau `SCHEDULED` bila belum.

## Data konfirmasi

- Member dan membership.
- Cabang serta actor penerima.
- Waktu uang diterima dan waktu dicatat.
- Nominal IDR opsional dalam integer rupiah.
- Nomor bukti/kuitansi opsional.
- Catatan yang tidak mengandung data sensitif.
- Idempotency key dan correlation ID.

## Reversal

Konfirmasi yang salah tidak dihapus atau diedit. Buat reversal dengan alasan dan approval. Bila membership sudah digunakan untuk check-in, sistem menandai kasus untuk review; status tidak diubah secara diam-diam.

## Laporan minimum

- Konfirmasi cash per hari, cabang, staf, dan paket.
- Membership pending cash.
- Reversal dan alasan.
- Aktivasi baru dari cash confirmation.
- Selisih rekap manual bila fitur cash shift dipakai.

## Di luar scope

- Payment gateway dan webhook pembayaran.
- Kartu, transfer, virtual account, QR payment, dan wallet.
- Auto-debit atau subscription billing.
- Settlement gateway, chargeback, dan refund otomatis.
- Akuntansi serta pajak lengkap.
