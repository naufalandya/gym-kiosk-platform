# Registrasi dan Onboarding

## Kanal registrasi

- Self-registration melalui web.
- Assisted registration oleh front desk.
- Lead conversion oleh sales.
- Bulk import untuk migrasi, dengan validasi dan dry run.
- Corporate membership melalui undangan perusahaan.

Semua kanal menghasilkan model data yang sama dan mencatat `registration_source`, campaign, referral, sales owner, serta home branch.

## Tahapan

1. Masukkan email/nomor telepon dan verifikasi OTP.
2. Deteksi akun yang mungkin sudah ada.
3. Isi bio wajib dan kontak darurat.
4. Pilih home branch, tujuan latihan, dan preferensi.
5. Baca serta setujui terms, privacy notice, waiver, dan consent terpisah.
6. Pilih paket, add-on, tanggal mulai, serta promo.
7. Tampilkan ringkasan harga, tanggal mulai, dan kebijakan.
8. Staf menerima cash dan membuat konfirmasi tunai.
9. Aktivasi otomatis setelah konfirmasi cash dan semua syarat terpenuhi.
10. Jadwalkan enrollment fingerprint di cabang.

## Data minimum

- Nama lengkap, nama panggilan, tanggal lahir, gender opsional sesuai kebutuhan bisnis.
- Nomor telepon dan email dengan status verifikasi.
- Alamat dan identitas hanya bila benar-benar diperlukan.
- Kontak darurat dan hubungan.
- Foto profil untuk verifikasi front desk, dengan consent.
- Home branch, preferred branch, preferred workout time.
- Tujuan latihan dan batasan yang dinyatakan sendiri; bukan diagnosis.
- Sumber lead, referral code, campaign, dan sales owner.

## State onboarding

`ACCOUNT_CREATED` → `CONTACT_VERIFIED` → `PROFILE_COMPLETED` → `CONSENTS_ACCEPTED` → `PLAN_SELECTED` → `PAYMENT_COMPLETED` → `MEMBERSHIP_ACTIVATED` → `BIOMETRIC_ENROLLED`.

Tahap biometrik bukan syarat mutlak menjadi member aktif bila tersedia metode akses alternatif.

## Kasus khusus

- Member di bawah umur: guardian, consent guardian, dan batas akses tertentu.
- Corporate: entitlement berasal dari sponsor tetapi identitas tetap milik member.
- Trial: tanggal, kuota, cabang, dan conversion window terbatas.
- Pembayaran tunai: aktivasi setelah kasir mengonfirmasi transaksi.
- Pending payment: profil tersimpan tetapi akses belum diberikan.
- Duplikat: jangan otomatis membuat akun baru; arahkan recovery atau review.

## Acceptance criteria

- Draft tidak hilang saat browser ditutup.
- Harga final yang ditampilkan sama dengan nominal cash yang harus dikonfirmasi staf.
- Consent menyimpan versi dokumen yang disetujui.
- Aktivasi tidak terjadi dua kali akibat callback payment berulang.
- Admin dapat melihat alasan onboarding belum selesai.
