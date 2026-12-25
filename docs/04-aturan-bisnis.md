# Aturan Bisnis Lintas Modul

## Identitas dan duplikasi

- Email atau nomor telepon terverifikasi tidak boleh dimiliki dua akun aktif dalam tenant yang sama.
- Sistem tetap memakai ID internal UUID; nomor telepon, email, atau nomor member bukan primary key.
- Dugaan duplikasi ditandai untuk review. Merge hanya oleh role berwenang dan tidak menghapus histori.
- Nomor member bersifat immutable setelah diterbitkan, kecuali migrasi resmi.

## Penentuan keaktifan

Member dianggap aktif jika memiliki membership berstatus `ACTIVE` atau status akses lain yang diizinkan policy pada waktu evaluasi. Tombol “aktif/nonaktif” di admin harus menjalankan transisi yang jelas, bukan mengubah boolean mentah.

## Waktu

- Simpan timestamp dalam UTC dan tampilkan sesuai timezone cabang/user.
- Periode membership berbasis local date tenant agar tidak bergeser karena timezone.
- Jam operasional yang melewati tengah malam harus didukung.
- Semua job renewal/expiry idempotent dan aman dijalankan ulang.

## Multi-cabang

- Setiap transaksi memiliki tenant ID dan cabang pemilik/kejadian jika relevan.
- Paket menentukan `home_only`, daftar cabang, tier cabang, atau `all_branches`.
- Harga, pajak, kapasitas, dan jam operasional dapat dioverride per cabang bila policy mengizinkan.
- Transfer home branch tidak memindahkan histori kunjungan atau transaksi lama.

## Konfirmasi pembayaran tunai

- Hak akses berbayar hanya aktif setelah staf berwenang mengonfirmasi uang tunai diterima, kecuali trial/complimentary.
- Konfirmasi tunai menyimpan member, paket, nominal opsional, cabang, penerima, waktu, dan nomor bukti opsional.
- Kesalahan konfirmasi tidak diedit diam-diam; gunakan reversal beralasan dan approval.
- Nominal disimpan sebagai integer minor unit atau decimal presisi tetap, tidak memakai floating point.
- Sistem tidak memproses payment gateway, kartu, virtual account, subscription charge, atau refund otomatis.

## Kehadiran

- Scan berulang dalam jendela anti-passback tidak membuat visit baru.
- Check-in ditolak bila membership tidak memberi entitlement, cabang tutup, akun diblokir, atau kapasitas penuh sesuai policy.
- Override menyimpan alasan dan actor.
- Data attendance hasil koreksi tetap menyimpan event asli.

## Data dan audit

- Catatan finansial, kehadiran, consent, dan audit tidak boleh hard delete melalui UI.
- Data sensitif hanya ditampilkan sesuai need-to-know.
- Ekspor besar berjalan asynchronous dan memiliki masa kedaluwarsa.
- Setiap event penting memakai idempotency key untuk mencegah duplikasi.

## Konfigurasi

Urutan precedence: global platform → tenant/brand → region/group → branch → pengecualian member. Setiap override menampilkan sumber nilai efektif agar admin tidak bingung.
