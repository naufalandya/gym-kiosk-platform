# Roadmap Implementasi

Roadmap memakai milestone berbasis kemampuan, bukan tanggal. Setiap fase harus selesai dengan security review, migration, monitoring, dan acceptance test yang relevan.

## Fase 0 — Discovery dan keputusan perangkat

- Finalisasi tenant/cabang, role, paket, status, dan approval.
- Pilih kandidat terminal/scanner fingerprint Android.
- Proof of concept SDK: enrollment, 1:N match, liveness, latency, kapasitas, offline, dan licensing.
- Threat model biometrik serta review privacy/legal.
- Definisi KPI, taxonomy reason, dan migration inventory.

**Exit:** perangkat layak dibuktikan di kondisi nyata dan data model inti disetujui.

## Fase 1 — Foundation web dan admin

- Identity, login/MFA, tenant, branch, role, scope, audit.
- Web admin shell dan dashboard cabang dasar.
- Member registration assisted/self-service.
- Profil 360°, consent/waiver, duplicate detection.
- Product/price/membership dan manual activation.

**Exit:** member dapat didaftarkan dan statusnya dapat ditelusuri tanpa spreadsheet.

## Fase 2 — Cash confirmation dan lifecycle

- Membership order, cash confirmation, dan bukti opsional.
- Aktivasi otomatis idempotent setelah cash dikonfirmasi.
- Renewal manual, expiry, freeze, cancel, dan reactivation.
- Cash reversal serta approval dasar.
- Notification transactional.

**Exit:** alur registrasi, konfirmasi cash, membership aktif, dan expiry berjalan end-to-end.

## Fase 3 — Android fingerprint attendance

- Device registration, kiosk mode, health monitoring.
- Enrollment dengan consent dan operator verification.
- Fingerprint match, backend access evaluation, visit.
- Anti-passback, manual fallback, correction.
- Offline cache/queue dan reconciliation.

**Exit:** pilot satu cabang memenuhi latency, accuracy, privacy, dan recovery criteria.

## Fase 4 — Multi-cabang dan operasional

- Branch group/scope, cross-club entitlement, home branch transfer.
- Admin multi-cabang dan comparative dashboard.
- Classes, booking, waitlist, attendance.
- Trainer/PT, staff/shift, ticket/incident.
- Facility/equipment dasar.

**Exit:** beberapa cabang dapat beroperasi dengan policy konsisten dan data terisolasi.

## Fase 5 — Analytics dan retention

- Warehouse/read model dan metric catalog.
- Executive, attendance, revenue, funnel, retention dashboards.
- At-risk rule, outreach queue, reactivation measurement.
- Scheduled report/export dan data quality monitoring.

**Exit:** angka manajemen dapat direkonsiliasi dan tindakan retensi dapat diukur.

## Fase 6 — Scale dan optimization

- Corporate membership, promotion/referral, POS/inventory.
- Advanced reconciliation, forecasting, experimentation.
- Performance tuning, HA/DR drill, security test, access certification.
- Vendor/device fleet expansion.

## Prioritas MVP

P0: auth, tenant/branch, RBAC/scope, member, membership, cash confirmation, consent, audit, fingerprint kiosk, check-in, fallback, device health.

P1: classes, PT, freeze/cancel/cash-reversal workflow, multi-branch comparison, notifications, retention basics.

P2: CRM, campaign, POS, equipment, advanced analytics, experimentation.
