# Keamanan dan Privasi

## Klasifikasi data

- Publik: daftar cabang/fasilitas yang memang dipublikasikan.
- Internal: jadwal staf, konfigurasi operasional.
- Confidential: profil member, transaksi, komunikasi.
- Restricted: credential, dokumen identitas, data kesehatan, biometric template/reference.

## Authentication

- Member: OTP/passkey/password sesuai threat model, rate limit, dan recovery aman.
- Staf/admin: MFA wajib, session timeout, risk-based challenge, dan device/session management.
- Kiosk: device identity unik, credential rotatable, remote revoke, bukan akun staf bersama.
- Service account: scope sempit, secret rotation, dan non-interactive policy.

## Authorization

Backend menerapkan RBAC + data scope + field masking. Test negatif lintas tenant/cabang wajib. Privileged operation memakai step-up authentication, reason, approval, dan audit.

## Biometrik

- Validasi dasar hukum dan regulasi Indonesia bersama penasihat yang kompeten sebelum produksi.
- Consent eksplisit dan terpisah; sediakan alternatif yang setara.
- Jangan simpan raw image setelah ekstraksi jika tidak mutlak diperlukan.
- Encrypt template at rest/in transit dan pisahkan linkage identity.
- Batasi retention, support revoke/delete, dan dokumentasikan vendor/subprocessor.
- Threshold, false accept/reject, liveness, serta bias/quality diuji pada kondisi nyata.
- Kebocoran template tidak dapat “mengganti jari”; incident response harus menganggapnya berdampak tinggi.

## Application security

Validasi input, CSRF/XSS/SQLi protection, secure cookies, CSP, dependency scanning, secret scanning, upload malware scan, rate limiting, dan security headers. Sistem tidak menyimpan kredensial pembayaran karena hanya mencatat konfirmasi cash.

## Privacy operations

Purpose limitation, data minimization, retention schedule, access/correction/export/deletion workflow, consent ledger, breach response, vendor assessment, dan cross-border review. Log/analytics tidak memuat sensitive payload.

## Backup dan disaster recovery

Backup terenkripsi, akses terbatas, immutable/offline copy sesuai risiko, restore drill, serta key recovery procedure. Penghapusan data harus mempertimbangkan backup retention dan legal hold.
