# Stack Teknis Fase 1

Status: diterapkan sebagai foundation pada 15 September 2026.

## Keputusan

| Lapisan | Teknologi | Alasan |
|---|---|---|
| Backend | Go 1.25, `net/http`, modular monolith | Deployment sederhana, concurrency kuat, dependency inti minimum |
| Frontend web | React 19, TypeScript 7, Vite 8 | UI operasional interaktif, type safety, build cepat |
| UI | CSS design tokens + Lucide icons | Kontrol visual penuh, ringan, responsif, aksesibel |
| Android kiosk | Kotlin, Android SDK, adapter scanner | Integrasi SDK fingerprint vendor tetap terisolasi |
| Penyimpanan fase 1 | In-memory repository | Memvalidasi domain dan API tanpa mengunci database terlalu dini |
| Database production | Belum dikunci | Kandidat utama PostgreSQL; keputusan setelah ERD, beban, backup, dan hosting direview |

## Struktur backend

Backend memakai modular monolith, bukan microservices. Modul domain tidak mengetahui HTTP atau database.

```text
server/
├── cmd/api/                 # composition root dan lifecycle server
├── internal/gym/            # entity, business rule, service, repository contract
└── internal/httpapi/        # route, middleware, JSON, error mapping
```

Aturan implementasi:

- Route hanya mengurai request dan membentuk response.
- Business rule berada di service domain.
- Akses data melalui interface `Store` agar in-memory dapat diganti PostgreSQL.
- Scope cabang diverifikasi di server, bukan hanya disembunyikan di UI.
- Mutasi cash wajib memakai `Idempotency-Key`.
- Setiap konfirmasi cash membuat audit event dalam operasi penyimpanan yang sama.

## Struktur frontend

```text
web/
├── src/api.ts               # typed API client
├── src/types.ts             # kontrak frontend
├── src/App.tsx              # login, shell, dashboard, direktori, profil, form
├── src/styles.css           # token dan responsive rules
└── src/App.test.tsx         # smoke test komponen
```

Vite mem-proxy `/api` ke Go pada port `8080` saat development. Produksi sebaiknya memakai satu origin melalui reverse proxy.

## Batasan foundation

- Autentikasi memakai session cookie, CSRF, dan MFA TOTP; user store masih satu admin seed in-memory.
- Tanpa `GYMOPS_DATABASE_URL`, data kembali ke seed setiap API restart; dengan PostgreSQL data persisten.
- Angka visits, occupancy, dan retention masih berasal dari seed/read model sederhana.
- Belum ada migration, background job, object storage, atau observability production.
- Android belum memanggil API Go dan scanner tetap mock.

## Gate sebelum production

1. PostgreSQL, migration, backup, dan restore drill.
2. Authentication session/OIDC, MFA admin, CSRF, rate limit, dan secret management.
3. OpenAPI yang menjadi kontrak lintas web dan Android.
4. Transactional outbox untuk event kritis.
5. Structured audit storage yang append-only.
6. CI, SAST, dependency scan, integration test, dan deployment environment.
