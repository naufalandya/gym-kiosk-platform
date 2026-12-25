# Keputusan Pembayaran Cash

Status: Accepted, menggantikan shortlist payment gateway sebelumnya.

## Scope

- Pembayaran terjadi di luar sistem dan dianggap tunai.
- Sistem tidak menerima kartu, transfer, virtual account, QR payment, atau recurring charge.
- Staf berwenang hanya menekan konfirmasi bahwa cash sudah diterima.
- Konfirmasi cash dapat mengaktifkan membership yang masih `PENDING_CASH`.

## Data minimum

- `confirmation_id` dan `idempotency_key`.
- Member dan membership.
- Cabang penerima.
- Actor/staf penerima.
- Waktu diterima dan waktu dicatat.
- Nominal serta nomor bukti bersifat opsional sesuai kebijakan bisnis.
- Catatan/alasan untuk transaksi khusus.

## Status

`PENDING_CASH` → `CONFIRMED` → membership `ACTIVE` atau `SCHEDULED` sesuai tanggal mulai.

Jika salah catat, buat `REVERSED`; jangan menghapus konfirmasi lama. Reversal harus menyimpan actor, alasan, waktu, serta approval bila membership sudah dipakai masuk.

## Guardrail

- Hanya front desk/admin dengan branch scope yang tepat dapat mengonfirmasi.
- Request berulang dengan idempotency key sama tidak membuat konfirmasi kedua.
- Cabang penerima dan actor wajib terekam.
- Aktivasi dan audit berada dalam satu transaksi logis.
- Sistem tidak menyimpan data kartu atau credential pembayaran apa pun.
