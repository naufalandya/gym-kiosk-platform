# GymOps Go API

Backend modular monolith menggunakan Go standard library dengan session
authentication, MFA TOTP, dan repository PostgreSQL opsional.

## Menjalankan

```powershell
go run ./cmd/api
```

API tersedia di `http://localhost:8080`. Tanpa `GYMOPS_DATABASE_URL`, server
memakai penyimpanan in-memory yang di-seed saat startup.

## Verifikasi

```powershell
go build ./...
go test ./...
go vet ./...
```

## Endpoint

Autentikasi:

- `POST /api/v1/auth/login`
- `POST /api/v1/auth/mfa/verify`
- `GET /api/v1/auth/session`
- `POST /api/v1/auth/logout`

Manajemen staf (superadmin):

- `GET /api/v1/staff`
- `POST /api/v1/staff`
- `PATCH /api/v1/staff/{userID}`
- `POST /api/v1/staff/{userID}/password`
- `POST /api/v1/staff/{userID}/mfa`
- `DELETE /api/v1/staff/{userID}/mfa`

Katalog paket:

- `GET /api/v1/plans`
- `POST /api/v1/plans` (superadmin)
- `PATCH /api/v1/plans/{planCode}` (superadmin)

Dokumen & consent:

- `GET /api/v1/documents`
- `POST /api/v1/documents` (superadmin)
- `PATCH /api/v1/documents/{code}` (superadmin)
- `GET /api/v1/members/{memberID}/consents`
- `POST /api/v1/members/{memberID}/consents`

Domain (memerlukan session):

- `GET /healthz` (publik)
- `GET /api/v1/branches`
- `GET /api/v1/dashboard?branch_id=...`
- `GET /api/v1/members?branch_id=...&query=...`
- `GET /api/v1/members/{memberID}`
- `GET /api/v1/members/{memberID}/profile`
- `POST /api/v1/members`
- `POST /api/v1/members/{memberID}/cash-confirmations`
- `POST /api/v1/members/{memberID}/membership/renew`
- `POST /api/v1/members/{memberID}/membership/freeze`
- `POST /api/v1/members/{memberID}/membership/unfreeze`
- `POST /api/v1/members/{memberID}/membership/cancel`
- `POST /api/v1/members/{memberID}/membership/reactivate`
- `POST /api/v1/members/{memberID}/cash-reversals`

Approval (approver: superadmin, area manager, admin cabang):

- `GET /api/v1/approvals?status=...`
- `POST /api/v1/approvals/{approvalID}/approve`
- `POST /api/v1/approvals/{approvalID}/reject`

Fingerprint dan attendance:

- `POST /api/v1/kiosk/access/evaluate` (bearer token perangkat; tanpa session staf)
- `GET /api/v1/visits?branch_id=...&limit=...`
- `POST /api/v1/devices` (superadmin; token hanya dikembalikan saat registrasi)

Endpoint cash confirmation membutuhkan header `Idempotency-Key`. Permintaan
mutasi (POST/PUT/PATCH/DELETE) membutuhkan header `X-CSRF-Token`.

## Authentication

Login memakai email/password (hash bcrypt) dan menghasilkan session cookie
`HttpOnly`. Token session disimpan sebagai hash SHA-256 dengan masa berlaku 12
jam, dilindungi token CSRF. MFA TOTP (RFC 6238) aktif per akun; superadmin dapat
mengaktifkannya melalui endpoint staf, dan admin awal dapat diaktifkan MFA lewat
`GYMOPS_ADMIN_MFA_SECRET`. Actor (role dan branch scope) diambil dari session,
bukan lagi dari header identity. Akun staf dikelola melalui `UserStore`
(in-memory atau PostgreSQL); login menolak akun nonaktif.

## Penyimpanan

Service memakai repository interface. Bila `GYMOPS_DATABASE_URL` diisi, server
memakai PostgreSQL dan menjalankan migrasi core saat startup; bila kosong,
memakai in-memory store yang kembali ke seed setelah restart. Verifikasi koneksi
database dengan `go run ./cmd/dbcheck`.

## Environment

| Variabel | Default | Keterangan |
|---|---|---|
| `GYMOPS_ENV` | kosong | `production` mewajibkan database dan cookie secure |
| `GYMOPS_HTTP_ADDR` | `:8080` | Alamat listen HTTP |
| `GYMOPS_DATABASE_URL` | kosong | PostgreSQL bila diisi; in-memory bila kosong |
| `GYMOPS_SEED_DEMO` | `false` | Seed data demo ke PostgreSQL bila `true` |
| `GYMOPS_ADMIN_EMAIL` | `admin@gymops.local` | Email admin awal |
| `GYMOPS_ADMIN_PASSWORD` | `GymOpsDemo!2026` | Wajib diganti di production |
| `GYMOPS_ADMIN_NAME` | `Andya Admin` | Nama admin awal |
| `GYMOPS_ADMIN_MFA_SECRET` | kosong | Bila diisi, MFA admin aktif |
