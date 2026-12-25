# Bootstrap Superadmin & First-Run Setup

Dokumen ini menjelaskan cara akun superadmin pertama dibuat saat aplikasi baru
pertama kali dijalankan (belum ada superadmin sama sekali), plus kredensial
default untuk lingkungan development.

Sumber kode: `server/cmd/api/main.go` → fungsi `buildIdentity` dan
`promptSuperadmin`.

## Kredensial default (development)

| Akun | Email | Password | Role |
| --- | --- | --- | --- |
| Superadmin (owner utama) | `whatiwillbein1000days@gmail.com` | `Phoeblex25*` | `SUPERADMIN` |
| Admin | `andyakuliah@gmail.com` | `Phoeblex25*` | `SUPERADMIN` |

> **Penting:** kredensial ini hanya di-seed di mode **development** (tanpa
> `GYMOPS_ENV=production`). Ganti password ini sebelum dipakai ke lingkungan
> nyata. Jangan commit kredensial produksi ke repo.

## Alur saat aplikasi start

Saat server dinyalakan, `buildIdentity` mengecek: apakah sudah ada user dengan
role `SUPERADMIN`? Kalau **sudah ada** (mis. database persisten), akun lama
dipertahankan dan tidak ditimpa. Kalau **belum ada**, alur bootstrap berikut
jalan berurutan:

1. **Env var tersedia** — kalau `GYMOPS_ADMIN_EMAIL` dan
   `GYMOPS_ADMIN_PASSWORD` di-set, keduanya dipakai untuk membuat superadmin.
   Opsional: `GYMOPS_ADMIN_NAME` (default `Superadmin`) dan
   `GYMOPS_ADMIN_MFA_SECRET` (kalau diisi, MFA langsung aktif).
2. **Terminal interaktif** — kalau env kosong tapi dijalankan di terminal (stdin
   berupa TTY), muncul **wizard CLI first-run setup** (lihat bawah).
3. **Production non-interaktif** — kalau `GYMOPS_ENV=production`, env kosong, dan
   bukan terminal, server **menolak start** dengan pesan error yang jelas
   (mencegah start tanpa superadmin).
4. **Development non-interaktif** — fallback: seed superadmin default
   `whatiwillbein1000days@gmail.com`, lalu seed akun kedua
   `andyakuliah@gmail.com` secara otomatis.

## Wizard CLI first-run

Kalau tidak ada superadmin dan server dijalankan di terminal interaktif, muncul:

```
=== GymOps first-run setup: buat akun superadmin ===
Email superadmin: <ketik email>
Nama (opsional, default Superadmin): <ketik nama / kosongkan>
Password (min 8 karakter): <ketik password>
Ulangi password: <ketik ulang password>
```

Aturan validasi:

- Email superadmin **wajib** diisi.
- Nama boleh dikosongkan → otomatis jadi `Superadmin`.
- Password minimal **8 karakter** (`auth.MinPasswordLength`).
- Password dan konfirmasi harus **cocok**, kalau tidak proses dibatalkan.

Setelah selesai, akun superadmin dibuat dan server lanjut jalan.

## Cara menjalankan

```bash
# Development (pakai kredensial default / wizard kalau interaktif)
go run ./cmd/api

# Bootstrap superadmin lewat env var (cocok untuk deploy non-interaktif)
GYMOPS_ADMIN_EMAIL="owner@contoh.com" \
GYMOPS_ADMIN_PASSWORD="passwordkuat" \
GYMOPS_ADMIN_NAME="Owner" \
go run ./cmd/api

# Production (wajib superadmin via env atau CLI interaktif; kalau tidak, gagal start)
GYMOPS_ENV=production \
GYMOPS_DATABASE_URL="postgres://..." \
GYMOPS_ADMIN_EMAIL="owner@contoh.com" \
GYMOPS_ADMIN_PASSWORD="passwordkuat" \
go run ./cmd/api
```

## Env var terkait

| Env | Fungsi | Default |
| --- | --- | --- |
| `GYMOPS_ENV` | Set `production` untuk mode produksi | (kosong = development) |
| `GYMOPS_ADMIN_EMAIL` | Email superadmin bootstrap | — |
| `GYMOPS_ADMIN_PASSWORD` | Password superadmin bootstrap | — |
| `GYMOPS_ADMIN_NAME` | Nama tampilan superadmin | `Superadmin` |
| `GYMOPS_ADMIN_MFA_SECRET` | Secret TOTP; kalau diisi MFA langsung aktif | — |
| `GYMOPS_DATABASE_URL` | Koneksi PostgreSQL; kalau kosong pakai in-memory (reset tiap restart) | — |
