# Laporan Fase 3 — User Store dan Manajemen Staf

Tanggal verifikasi: 15 September 2026.

## Ringkasan

Fase ini memindahkan akun staf/admin dari satu admin seed in-memory menjadi
user store yang dapat dipersistenkan, serta menambahkan API dan halaman web
untuk superadmin mengelola akun staf: pembuatan, penetapan role dan cakupan
cabang, aktivasi/nonaktivasi, reset password, dan provisioning MFA.

## Hasil yang tersedia

- Interface `UserStore` dengan implementasi in-memory dan PostgreSQL.
- Tabel `users` (migrasi `002_users.sql`) menyimpan role, scope, dan status MFA.
- Migrasi dijalankan berurutan dari direktori embedded, siap untuk migrasi lanjutan.
- Superadmin dapat membuat akun staf dengan role dan cakupan cabang.
- Superadmin dapat memperbarui nama, role, cakupan cabang, dan status aktif.
- Reset password staf dengan kebijakan panjang minimum 12 karakter.
- Provisioning MFA per staf menghasilkan secret dan URL otpauth satu kali.
- Login menolak akun nonaktif; session akun yang dinonaktifkan langsung gugur.
- Guard mencegah superadmin menonaktifkan atau menurunkan akun sendiri.
- Seed admin awal bersifat idempotent sehingga aman pada restart persistent.
- Halaman web **Staf** khusus superadmin untuk seluruh operasi di atas.

## Endpoint manajemen staf

| Method | Endpoint | Fungsi |
|---|---|---|
| `GET` | `/api/v1/staff` | Daftar akun staf |
| `POST` | `/api/v1/staff` | Buat akun staf baru |
| `PATCH` | `/api/v1/staff/{id}` | Perbarui nama, role, scope, atau status |
| `POST` | `/api/v1/staff/{id}/password` | Reset password staf |
| `POST` | `/api/v1/staff/{id}/mfa` | Aktifkan MFA dan hasilkan secret |
| `DELETE` | `/api/v1/staff/{id}/mfa` | Nonaktifkan MFA staf |

Seluruh endpoint staf hanya dapat diakses oleh superadmin dan memerlukan session
valid serta header `X-CSRF-Token` untuk mutasi.

## Skema database

Migrasi `002_users.sql` membuat tabel `users` dengan `id`, `name`, `email`
(unik), `password_hash`, `role`, `branch_scope` (jsonb), `mfa_enabled`,
`mfa_secret`, `active`, dan timestamp. Index dibuat untuk pencarian per role.

## Verifikasi otomatis

```powershell
cd server
$env:GOCACHE = (Resolve-Path .gocache).Path
go build ./...
go vet ./...
go test ./...

cd ..\web
pnpm install
pnpm run test
pnpm run build
```

Hasil:

- Go build dan vet: lulus tanpa temuan.
- Go test: lulus termasuk siklus staf (create, deactivate, MFA) dan guard endpoint.
- Web component test dan Vite production build: lulus.

## Smoke test HTTP

Skenario yang berhasil pada store in-memory:

1. Superadmin login dan menerima token CSRF.
2. Superadmin membuat akun front desk dengan cakupan cabang Bekasi.
3. Permintaan create tanpa header CSRF ditolak `403`.
4. Daftar staf menampilkan admin dan akun baru.
5. Akun staf baru berhasil login.
6. Staf non-superadmin ditolak `403` saat mengakses daftar staf.
7. Aktivasi MFA mengembalikan secret; login staf berubah menjadi `mfaRequired`.
8. Akun yang dinonaktifkan ditolak `INVALID_CREDENTIALS` saat login.
9. Superadmin ditolak `400` ketika mencoba menonaktifkan akun sendiri.

## Batasan dan langkah berikutnya

- Login dan self-registration member belum tersedia (baru akun staf/admin).
- Belum ada rate limit login, lockout, dan audit khusus perubahan akun staf.
- Perubahan akun staf baru dicatat via log aplikasi, belum ke audit trail persistent.
- Belum ada integration test terhadap PostgreSQL nyata pada CI.
- Approval framework dan pendelegasian pembuatan staf oleh area manager belum ada.
