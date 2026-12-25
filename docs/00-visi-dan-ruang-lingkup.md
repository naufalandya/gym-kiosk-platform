# Visi dan Ruang Lingkup

## Visi

Membangun sistem operasi gym multi-cabang yang membuat perjalanan member sederhana dan operasional bisnis dapat diukur. Seorang member harus bisa mendaftar, membayar, aktif, masuk gym, ikut kelas, memakai personal trainer, dan memperpanjang membership tanpa proses manual yang membingungkan.

## Masalah yang diselesaikan

- Data member tersebar di spreadsheet atau tiap cabang.
- Sulit mengetahui apakah member masih aktif dan sejak kapan.
- Check-in mudah dimanipulasi atau lambat saat jam sibuk.
- Paket lintas cabang memiliki aturan yang tidak konsisten.
- Pembayaran gagal dan membership kedaluwarsa tidak ditindaklanjuti.
- Manajemen tidak mengetahui penyebab churn atau performa cabang secara dini.
- Perubahan oleh admin tidak memiliki audit trail.

## Sasaran produk

- Waktu registrasi mandiri kurang dari 5 menit.
- Validasi check-in online kurang dari 2 detik pada kondisi normal.
- Semua status membership dapat dijelaskan dari riwayat transaksi/status.
- Dashboard cabang tersedia maksimal T+1 untuk laporan teragregasi; kondisi operasional utama real-time.
- Admin hanya melihat dan mengubah data sesuai cakupan akses.
- Sistem tetap dapat menjalankan check-in terbatas saat internet cabang terganggu.

## Dalam cakupan

- Multi-tenant dan multi-cabang.
- Prospek, registrasi, KYC ringan, profil, consent, dan waiver.
- Paket membership, add-on, kontrak, aktivasi, renewal, freeze, cancel, transfer.
- Status pembayaran cash, kuitansi opsional, reversal, dan rekonsiliasi catatan kas.
- QR/check-in, attendance, access policy, dan occupancy.
- Kelas, booking, waitlist, no-show, dan trainer.
- Personal training, sesi, paket sesi, dan catatan progres.
- Staf, shift, role, permission, dan approval.
- CRM ringan: lead, trial, follow-up, referral, kampanye.
- Analytics eksekutif, cabang, kehadiran, pendapatan, dan retensi.
- Notification center, audit log, security, dan observability.

## Di luar MVP

- Payroll dan akuntansi penuh.
- Marketplace trainer eksternal.
- Telemedicine atau diagnosis medis.
- Kontrol IoT semua merek alat gym.
- Social feed kompleks.
- AI coaching yang membuat keputusan kesehatan berisiko tinggi.

## Keputusan platform tahap awal

- Portal member, front desk, trainer, admin, dan superadmin berbasis web responsif.
- Android tidak menjadi aplikasi member pada tahap awal.
- Aplikasi Android dipasang sebagai kiosk fingerprint di setiap cabang.
- Kiosk berkomunikasi dengan backend yang sama dan tidak menjadi sumber kebenaran status membership.
- Check-in alternatif tetap disediakan ketika fingerprint gagal atau perangkat offline.

## Prinsip produk

- Web responsif untuk member dan administrasi; Android khusus perangkat attendance.
- Konfigurasi fleksibel tetapi aturan inti konsisten.
- Self-service untuk pekerjaan rutin; approval untuk perubahan berisiko.
- Tidak ada hard delete untuk data finansial, kehadiran, dan audit.
- Bahasa utama Indonesia, dengan kesiapan lokalisasi.
