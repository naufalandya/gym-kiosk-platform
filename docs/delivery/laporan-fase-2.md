# Laporan Fase 2 — Authentication dan Persistence

Tanggal verifikasi: 15 September 2026.

## Ringkasan

Fase ini mengganti identity header development dengan authentication berbasis
session, menambahkan MFA TOTP untuk staf/admin, serta menyediakan repository
PostgreSQL persistent tanpa mengubah HTTP contract domain yang sudah ada.

## Hasil yang tersedia

- Login email/password dengan hash bcrypt dan kebijakan panjang minimum.
- Session cookie `HttpOnly`, `SameSite=Lax`, dan `Secure` otomatis di production.
- Token session disimpan sebagai hash SHA-256; masa berlaku 12 jam.
- MFA TOTP (RFC 6238) opsional dengan toleransi ±1 window dan batas percobaan.
- Proteksi CSRF berbasis token untuk metode POST/PUT/PATCH/DELETE.
- Middleware autentikasi menyuntikkan actor (role dan branch scope) dari session.
- Endpoint publik terbatas pada health check, login, dan verifikasi MFA.
- Repository PostgreSQL untuk branch, member, membership, cash, dan audit.
- Migrasi core embedded dan dijalankan otomatis saat startup dengan database.
- Konfirmasi cash tetap transaksional dan idempotent pada PostgreSQL.
- Utilitas `cmd/dbcheck` untuk memverifikasi koneksi database.
- Web admin memperoleh halaman login, langkah MFA, penanganan CSRF, dan logout.

## Endpoint autentikasi

| Method | Endpoint | Fungsi |
|---|---|---|
| `POST` | `/api/v1/auth/login` | Login; mengembalikan session atau tantangan MFA |
| `POST` | `/api/v1/auth/mfa/verify` | Verifikasi kode TOTP dan buat session |
| `GET` | `/api/v1/auth/session` | Ambil actor dan token CSRF session aktif |
| `POST` | `/api/v1/auth/logout` | Akhiri session dan hapus cookie |

Endpoint domain fase 1 tetap sama, ditambah `GET /api/v1/members/{id}/profile`
untuk detail 360° (timeline dan riwayat cash). Semua endpoint domain kini
memerlukan session valid; permintaan mutasi memerlukan header `X-CSRF-Token`.

## Konfigurasi environment

| Variabel | Default | Keterangan |
|---|---|---|
| `GYMOPS_ENV` | kosong | `production` mewajibkan database dan cookie secure |
| `GYMOPS_HTTP_ADDR` | `:8080` | Alamat listen HTTP |
| `GYMOPS_DATABASE_URL` | kosong | Bila diisi memakai PostgreSQL; bila kosong in-memory |
| `GYMOPS_SEED_DEMO` | `false` | Seed data demo ke PostgreSQL bila `true` |
| `GYMOPS_ADMIN_EMAIL` | `admin@gymops.local` | Email admin awal |
| `GYMOPS_ADMIN_PASSWORD` | `GymOpsDemo!2026` | Wajib diganti di production |
| `GYMOPS_ADMIN_NAME` | `Andya Admin` | Nama admin awal |
| `GYMOPS_ADMIN_MFA_SECRET` | kosong | Bila diisi, MFA admin aktif |

## Skema database

Migrasi `001_core.sql` membuat tabel `branches`, `members`, `memberships`,
`cash_confirmations`, dan `audit_events` beserta foreign key, unique constraint
idempotency, dan index pencarian nama serta audit per subjek.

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

- Go build: lulus untuk `cmd/api`, `cmd/dbcheck`, dan seluruh package internal.
- Go vet: lulus tanpa temuan.
- Go test: lulus pada package `auth`, `gym`, dan `httpapi`.
- Web component test: 1 test lulus.
- TypeScript check dan Vite production build: lulus.

## Batasan dan langkah berikutnya

- User store autentikasi masih in-memory dengan satu admin seed; perlu tabel
  user, manajemen staf, dan penetapan role/scope oleh superadmin.
- Belum ada rate limit login, lockout, dan audit khusus autentikasi.
- Belum ada integration test terhadap PostgreSQL nyata pada CI.
- Belum ada OpenAPI dan tooling migrasi berversi selain migrasi core tunggal.
- Rotasi session, refresh, dan revoke lintas perangkat belum tersedia.
