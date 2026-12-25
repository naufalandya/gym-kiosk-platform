# Paket Membership

## Struktur katalog

Paket dipisahkan menjadi product definition, price book, contract terms, dan entitlement. Pemisahan ini memungkinkan nama paket sama memiliki harga berbeda per periode/cabang tanpa mengubah kontrak lama.

## Jenis paket

- Harian, trial, weekly pass.
- Bulanan prepaid.
- Bulanan yang diperpanjang manual setelah pembayaran cash berikutnya.
- Kontrak 3/6/12 bulan.
- All-club atau home-club only.
- Tier cabang: standard, premium, flagship.
- Off-peak berdasarkan hari/jam.
- Corporate, student, family, atau complimentary.
- Add-on: kelas premium, locker, towel, sauna, parking, PT.

## Konfigurasi paket

- Nama publik/internal dan deskripsi.
- Periode, tanggal mulai, commitment term, dan renewal.
- Harga, enrollment fee, deposit, pajak, prorate.
- Cabang/tier yang diizinkan.
- Jam akses, visit quota, cooldown, guest pass.
- Kelas yang termasuk dan booking window.
- Freeze quota, notice period cancel, dan kebijakan cash reversal.
- Eligibility, age restriction, corporate eligibility.
- Sales channel, publish window, dan stok/kuota bila ada.

## Versioning

Paket yang sudah dibeli tidak diedit secara retroaktif. Perubahan membuat versi baru dengan `effective_from`. Membership lama tetap mereferensikan snapshot terms dan harga yang disepakati.

## Upgrade dan downgrade

- Upgrade dapat segera dengan prorate atau efektif periode berikutnya.
- Downgrade biasanya efektif saat renewal berikutnya.
- Simulasikan biaya, credit, perubahan expiry, serta entitlement sebelum konfirmasi.
- Simpan old plan, new plan, nilai adjustment, actor, dan effective date.

## Entitlement evaluation

Backend menghitung akses berdasarkan membership, add-on, branch policy, waktu, freeze/suspension, outstanding, dan pengecualian. UI tidak boleh menyimpulkan akses hanya dari label paket.

## Approval

Complimentary, custom price, backdated start, manual extension, dan diskon di atas limit memerlukan approval serta alasan.
