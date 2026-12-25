# Acceptance Criteria

## Registrasi

- Kontak wajib diverifikasi sebelum akun aktif.
- Sistem mendeteksi kandidat duplikat sebelum membuat member baru.
- Consent menyimpan versi dokumen dan waktu persetujuan.
- Registrasi menunjukkan harga referensi, tanggal mulai, dan cancel policy.
- Konfirmasi cash berulang dengan idempotency key sama menghasilkan satu konfirmasi dan satu aktivasi.

## Status dan profil

- Admin/member melihat active/inactive beserta reason yang benar.
- “Member sejak” tidak berubah saat renewal atau reactivation.
- Current active since berubah setelah lapse dan reactivation.
- Timeline menjelaskan setiap status dengan actor, waktu efektif, dan alasan.
- Cabang di luar scope tidak dapat mengakses profil.

## Multi-cabang

- Home-only package ditolak di cabang lain.
- All-club/tier package mengikuti daftar/tier yang efektif.
- Transfer home branch tidak memindahkan histori lama.
- Dashboard area hanya menjumlahkan cabang dalam scope.
- Timezone cabang digunakan untuk jam operasional dan laporan harian.

## Fingerprint enrollment

- Hanya operator berwenang dapat membuka mode enrollment.
- Consent biometrik aktif diperiksa sebelum capture.
- Quality minimum dan verification test harus lolos.
- Raw image tidak tersimpan setelah proses.
- Revoke membuat template tidak dapat dipakai dan meninggalkan audit.
- Member tanpa fingerprint tetap mempunyai fallback yang layak.

## Check-in

- Valid member menerima satu visit dalam target performa.
- Scan ulang dalam cooldown tidak membuat visit kedua.
- Expired/frozen/suspended/cabang tidak eligible menghasilkan reason code tepat.
- Kiosk hanya menampilkan pesan yang aman untuk ruang publik.
- Override memerlukan actor dan reason.
- Attendance correction mempertahankan event asli.

## Offline

- Cache expired tidak dapat memberi provisional grant.
- Queue selamat setelah app restart.
- Event yang terkirim ulang dideduplikasi server.
- Setelah online, reconciliation menandai konflik tanpa menghapus histori.
- Revoked device tidak dapat mengirim event valid.

## Cash confirmation

- Membership tetap pending sebelum cash dikonfirmasi.
- Konfirmasi oleh actor di luar branch scope ditolak.
- Konfirmasi valid mengaktifkan membership tepat satu kali.
- Reversal tidak menghapus histori konfirmasi awal.
- Reversal setelah member check-in memerlukan review/approval.

## Kelas dan PT

- Booking tidak melewati capacity.
- Waitlist promotion tidak mengisi kursi dua kali.
- Cancel cutoff menghasilkan penalty yang tepat.
- Gym visit tidak otomatis menjadi class attendance.
- Sesi PT selesai mengurangi saldo tepat satu kali.

## Hak akses

- Permission diuji di API walaupun tombol disembunyikan.
- Admin cabang A tidak dapat query cabang B dengan mengganti parameter.
- Trainer hanya melihat assigned member/roster.
- Perubahan role mencabut/refresh session lama.
- Export sesuai scope, masked, expiring, dan audited.

## Analytics

- Setiap KPI memiliki definisi, denominator, timezone, dan last refresh.
- Drill-down menjumlah ke angka agregat dalam tolerance yang disepakati.
- Corrected/late offline events masuk pada refresh berikutnya.
- Cabang tanpa data ditandai missing, bukan dianggap nol.
- Forecast dan actual ditampilkan terpisah.

## Reliability dan security

- Backup restore diuji.
- Secret tidak ada di source code/log.
- Audit kritis terbentuk bahkan ketika notification gagal.
- PII/biometric/payment data tidak bocor ke analytics/log.
- Critical alerts memiliki owner dan runbook.
