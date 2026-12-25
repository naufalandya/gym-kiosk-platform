# Katalog Paket Awal

Katalog ini adalah baseline untuk menguji data model. Harga sengaja belum ditentukan.

## Produk P0

| Kode | Produk | Durasi | Cabang | Renewal | Catatan |
|---|---|---:|---|---|---|
| `TRIAL_1D` | Trial satu hari | 1 hari | Cabang terpilih | Tidak | Satu kali per person |
| `BASIC_1M` | Basic bulanan | 1 bulan | Home club | Opsional | Akses jam reguler |
| `BASIC_12M` | Basic tahunan | 12 bulan | Home club | Opsional | Commitment term |
| `ALLCLUB_1M` | All Club bulanan | 1 bulan | Semua cabang eligible | Opsional | Tier restriction opsional |
| `ALLCLUB_12M` | All Club tahunan | 12 bulan | Semua cabang eligible | Opsional | Commitment term |
| `CORPORATE_1M` | Corporate bulanan | 1 bulan | Sesuai kontrak | Ya/Invoice | Sponsor eligibility |

## Add-on P1

| Kode | Add-on | Unit | Rule utama |
|---|---|---|---|
| `PT_5` | Lima sesi PT | 5 sesi | Expiry dan trainer tier |
| `PT_10` | Sepuluh sesi PT | 10 sesi | Expiry dan transfer rule |
| `PREMIUM_CLASS` | Kelas premium | Bulanan | Booking quota |
| `LOCKER_MONTHLY` | Locker | Bulanan | Cabang dan stok locker |
| `GUEST_PASS` | Guest pass | Per kunjungan | Sponsor hadir dan validity |

## Aturan default untuk validasi

- Start date hari pembayaran atau tanggal yang dipilih dalam window yang diizinkan.
- Aktivasi setelah payment confirmed dan consent wajib lengkap.
- Renewal tidak mengubah `first_activated_at`.
- Freeze hanya untuk paket dengan durasi minimal yang ditentukan policy.
- Upgrade dapat segera dengan prorate; downgrade periode berikutnya.
- Trial tidak dapat diulang dengan akun/telepon/identitas berbeda yang terdeteksi duplikat.
- All-club tetap tunduk pada tier, jam, kapasitas, suspension, dan closure.

## Edge case yang wajib diuji

- Pembayaran sukses setelah start date lewat.
- Upgrade ketika membership sedang freeze.
- Cancel ketika ada cash reversal parsial.
- Dua membership overlap.
- Transfer home branch saat ada booking mendatang.
- Corporate sponsor berhenti tetapi member masih memiliki add-on pribadi.
- Renewal callback terkirim dua kali.
