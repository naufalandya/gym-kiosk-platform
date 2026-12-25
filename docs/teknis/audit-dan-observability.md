# Audit dan Observability

## Audit event

Audit menjawab siapa melakukan apa, terhadap objek mana, kapan, dari mana, mengapa, dan hasilnya. Simpan actor, effective role/scope, action, subject, before/after yang aman, reason, approval, IP/device, correlation ID, dan timestamp.

## Aksi wajib audit

Login/admin MFA, profile lookup sensitif, status membership, activation/backdate, entitlement override, fingerprint enroll/revoke, attendance correction, cash confirmation/reversal, role change, export, configuration publish, impersonation, dan data request.

## Keamanan audit

Append-only secara logis, akses baca terbatas, tamper evidence, retention policy, timestamp tepercaya, dan redaction. Audit tidak boleh menyimpan password, OTP, secret, raw fingerprint, atau full card detail.

## Application logs

Structured logs dengan severity, service, environment, correlation ID, request ID, tenant/branch pseudonymous reference, error code, dan latency. PII disaring otomatis.

## Metrics

- API throughput/error/latency.
- Database/queue/cache health.
- Check-in decision latency dan denial.
- Device heartbeat, offline duration, queue depth, sensor error.
- Cash confirmation conflict atau reversal gagal.
- Job lag untuk expiry/renewal/notification.
- Web error dan critical workflow success rate.

## Tracing

Trace satu perjalanan dari kiosk/web → API → database/queue → integration tanpa memasukkan payload sensitif. Correlation ID ditampilkan pada error support-safe.

## Alerting

Alert berdasarkan dampak dan SLO, memiliki owner, runbook, severity, deduplication, silence expiry, dan post-incident review. Dashboard hijau tidak menggantikan synthetic check terhadap alur login/check-in/payment.
