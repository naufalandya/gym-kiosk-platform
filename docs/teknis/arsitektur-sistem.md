# Arsitektur Sistem

## Surface

- Web member portal yang responsif.
- Web staff/front desk/trainer.
- Web admin cabang, multi-cabang, dan superadmin.
- Android fingerprint kiosk.
- Backend API sebagai sumber kebenaran.
- Worker/scheduler untuk expiry, notification, dan analytics.

## Arsitektur awal yang disarankan

Mulai dengan modular monolith agar aturan bisnis konsisten dan deployment sederhana. Pisahkan modul secara tegas: Identity, Organization, Member, Membership, Catalog, Billing, Access, Attendance, Class, PT, Staff, CRM, Support, Notification, Audit, dan Analytics Export. Ekstraksi menjadi service dilakukan ketika kebutuhan scale/team membenarkannya.

## Komponen

- Web frontend dengan role-aware navigation, bukan role-only security.
- API stateless dengan authorization dan tenant scope di setiap request.
- Relational database untuk transaksi inti.
- Object storage untuk dokumen/attachment.
- Queue untuk pekerjaan asynchronous dan event integration.
- Cache untuk reference data serta entitlement snapshot yang aman.
- Analytics warehouse/read model untuk query berat.
- Monitoring log, metric, trace, alert, dan audit terpisah.

## Multi-tenancy

Semua tabel tenant-owned memiliki `tenant_id`. Branch-scoped record juga memiliki `branch_id`. Repository/query layer menerapkan scope otomatis dan test kebocoran data lintas tenant. Bila hanya satu brand, pola ini tetap berguna untuk masa depan.

## Consistency

- Membership activation, cash confirmation, dan attendance memakai transaksi database.
- Outbox pattern menerbitkan event setelah commit.
- Consumer idempotent menggunakan event ID.
- Webhook menyimpan payload minimum, signature result, attempt, dan processing status.
- Report eventual consistency diberi label last refreshed.

## Deployment

Environment dev/staging/production terpisah. Secret tidak berada di repository. Database migration backward-compatible, backup terenkripsi, restore diuji, serta rollout dapat menggunakan feature flag/canary per cabang.

## Non-functional target awal

- Availability operasional sesuai jam cabang.
- P95 check-in online di bawah 2 detik end-to-end.
- RPO/RTO ditentukan bisnis dan diuji.
- Audit kritis tidak hilang saat integrasi eksternal gagal.
- Sistem dapat menambah cabang tanpa membuat deployment terpisah.
