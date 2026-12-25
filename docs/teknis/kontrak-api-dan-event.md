# Kontrak API dan Event

## Prinsip API

- Versioned, tenant-aware, dan authorization di server.
- Error terstruktur: code stabil, pesan aman, field error, correlation ID.
- Pagination cursor untuk daftar besar.
- Idempotency key untuk registrasi, cash confirmation, check-in, dan command penting.
- Optimistic locking/version untuk update yang berpotensi bentrok.
- PII masked secara default sesuai permission.

## Kelompok endpoint konseptual

- `/auth`, `/accounts`, `/sessions`
- `/tenants`, `/regions`, `/branches`, `/devices`
- `/members`, `/memberships`, `/entitlements`, `/consents`, `/biometrics`
- `/catalog`, `/prices`, `/membership-orders`, `/cash-confirmations`
- `/access/evaluate`, `/access-attempts`, `/visits`
- `/classes`, `/sessions`, `/bookings`, `/waitlist`
- `/trainers`, `/pt-packages`, `/pt-sessions`
- `/staff`, `/shifts`, `/roles`, `/approvals`
- `/leads`, `/campaigns`, `/tickets`, `/incidents`
- `/reports`, `/exports`, `/audit-events`

## Contoh command check-in

Request membawa event ID, kiosk/device ID, branch ID, occurred-at, biometric subject reference hasil matcher, match score band, SDK/algorithm version, dan offline flag. API mengembalikan decision code, visit ID bila granted, display-safe message, warning, serta server time.

Jangan mengirim raw fingerprint image melalui API bisnis umum.

## Event domain

- `member.registered`, `membership.activated`, `membership.expired`
- `membership.frozen`, `membership.cancelled`, `membership.reactivated`
- `cash.confirmed`, `cash.reversed`
- `access.granted`, `access.denied`, `visit.closed`
- `biometric.enrolled`, `biometric.revoked`, `device.offline`
- `booking.created`, `class.attended`, `pt_session.completed`
- `ticket.sla_at_risk`, `incident.created`

## Event envelope

`event_id`, `event_type`, `version`, `tenant_id`, `occurred_at`, `recorded_at`, `actor`, `subject`, `correlation_id`, `causation_id`, dan payload minimum.

## Webhook

Signature verification, timestamp tolerance, replay protection, retry exponential, dead-letter queue, idempotent processing, dan dashboard delivery. Secret dapat dirotasi dengan overlap window.
