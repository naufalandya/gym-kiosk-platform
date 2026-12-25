# Freeze, Pembatalan, dan Reaktivasi

## Freeze

Freeze menunda sebagian atau seluruh entitlement tanpa menghapus membership.

Konfigurasi:

- Alasan yang diizinkan: medis, perjalanan, kehamilan, administratif, goodwill.
- Durasi minimum/maksimum dan kuota per tahun kontrak.
- Biaya freeze dan bukti pendukung bila dibutuhkan.
- Apakah tanggal expiry bergeser atau tetap berjalan.
- Add-on mana yang ikut freeze.
- Lead time dan siapa yang dapat menyetujui.

Overlap freeze dilarang. Perubahan tanggal setelah disetujui menjadi amendment ber-audit.

## Pembatalan

- `cancel_requested_at` berbeda dari `cancel_effective_at`.
- Tampilkan notice period, commitment tersisa, cash reversal/credit status bila ada, dan akses sampai tanggal efektif.
- Capture reason code terstruktur serta komentar opsional.
- Sediakan save offer yang etis: freeze, downgrade, pindah cabang, atau bantuan; member tetap dapat melanjutkan cancel.
- Permintaan cancel tidak menghapus hak akses sebelum tanggal efektif.

## Reaktivasi

Reaktivasi dapat memakai membership lama bila sesuai policy atau membuat kontrak baru. Sistem harus:

- Memeriksa outstanding dan status ban/suspension.
- Menentukan harga/terms yang berlaku sekarang.
- Menetapkan `current_active_since` baru tanpa mengubah `first_activated_at`.
- Mengaktifkan kembali entitlement hanya setelah syarat terpenuhi.
- Meminta re-enrollment fingerprint jika template sudah dicabut/kedaluwarsa.

## Early termination dan cash reversal

Sistem hanya mencatat keputusan reversal, nominal referensi, alasan, approver, dan perubahan membership. Penyerahan uang kembali dilakukan secara kas di luar aplikasi dan kemudian ditandai selesai oleh staf berwenang.

## Metrik alasan churn

Gunakan taxonomy: harga, pindah lokasi, fasilitas, crowding, pelayanan, kurang penggunaan, kesehatan, pembayaran, kompetitor, sementara, dan lainnya. Pisahkan alasan pilihan member dari kategori hasil review admin.
