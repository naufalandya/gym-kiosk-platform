# Asumsi Produk Awal

## Model bisnis

- Satu brand gym dengan banyak cabang pada rilis pertama.
- Cabang dikelompokkan dalam region/area.
- Member dapat memiliki paket home-club, tier, atau all-club.
- Penjualan terjadi melalui web atau assisted sales/front desk.
- Pembayaran dilakukan secara tunai; sistem hanya mencatat konfirmasi dan mengubah status membership.
- Front desk selalu tersedia sebagai fallback akses pada jam operasional awal.

## Skala desain awal

Angka berikut adalah target engineering untuk mencegah desain terlalu sempit, bukan proyeksi bisnis:

- Hingga 100 cabang per tenant.
- Hingga 500.000 member historis.
- Hingga 100.000 member aktif.
- Hingga 5 kiosk per cabang.
- Hingga 10.000 access attempt per jam pada peak gabungan.
- Dua fingerprint template per member bila policy dan consent mengizinkan.

## Operasional

- Cabang mempunyai timezone, jam, kapasitas, fasilitas, dan kiosk sendiri.
- Status membership dapat berubah otomatis maupun melalui workflow ber-approval.
- Kunjungan lintas cabang selalu menyimpan home branch dan visited branch.
- Event offline dapat terlambat tetapi tidak boleh terduplikasi.
- Semua tindakan sensitif memiliki audit trail.

## Batas biometrik

- Fingerprint digunakan untuk identifikasi attendance, bukan sebagai persetujuan pembayaran.
- Member dapat menolak/mencabut consent dan memakai fallback.
- Raw image dibuang setelah extraction kecuali uji laboratorium terisolasi dengan consent khusus.
- Template dienkripsi dan linkage ke member dipisah.
- Satu hasil kandidat di bawah threshold tidak boleh dianggap match.

## Asumsi yang perlu divalidasi

- Apakah semua cabang memiliki front desk selama jam buka.
- Apakah akses tetap diperlukan saat internet mati.
- Apakah turnstile akan dikendalikan langsung atau hanya mencatat attendance.
- Apakah kontrak corporate menjadi MVP.
- Berapa lama histori dan template biometrik harus disimpan.
- Apakah member minor diperbolehkan dan bagaimana guardian consent dilakukan.
