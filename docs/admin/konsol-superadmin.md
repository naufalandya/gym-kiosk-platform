# Konsol Superadmin

## Ringkasan

Konsol superadmin mengelola seluruh tenant/brand dan semua cabang. Tampilan awal berisi health bisnis, operasional, keamanan, integrasi, dan alert yang memerlukan keputusan.

## Modul

- Tenant/brand profile, legal entity, timezone, currency, dan locale.
- Region, branch, facility, serta lifecycle cabang.
- Global product catalog, price book, tax, contract terms, dan entitlement.
- Role, permission, scope, approval limit, dan segregation of duties.
- User/staff lifecycle serta privileged access review.
- Messaging, fingerprint vendor, webhook operasional, dan integration credential.
- Global reason code, status policy, notification template, dan feature flag.
- Audit explorer, incident, data request, retention, serta security center.
- Consolidated analytics dan scheduled export.

## Control center

- Cabang/device offline atau app version usang.
- Cash confirmation conflict dan reconciliation exception.
- Spike access denial, fingerprint false match review, atau override.
- Membership job tertunda, queue backlog, dan notification failure.
- Permission change, suspicious login, dan mass export.

## Perubahan berisiko

Publish paket global, perubahan permission, credential rotation, mass adjustment, data export, backdate besar, dan feature rollout memerlukan preview dampak, alasan, approval bila perlu, serta audit.

## Impersonation

Default-nya tidak tersedia. Jika benar-benar dibutuhkan, gunakan just-in-time access, MFA, alasan/tiket, durasi singkat, banner jelas, larangan aksi tertentu, dan complete audit trail.

## Data governance

Superadmin mengelola taxonomy, metric definition, data retention, consent version, legal hold, export policy, serta anonymization request. Memiliki role superadmin tidak otomatis mengizinkan melihat template biometrik atau catatan kesehatan mentah.
