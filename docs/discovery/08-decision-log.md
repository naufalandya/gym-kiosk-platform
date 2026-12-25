# Decision Log

## D-001 — Surface produk

- Status: Accepted
- Keputusan: aplikasi utama berbasis web; Android hanya kiosk fingerprint pada fase awal.
- Alasan: administrasi dan member self-service lebih cepat dikembangkan serta tidak memerlukan instalasi aplikasi member.

## D-002 — Sensor biometrik

- Status: Accepted
- Keputusan: tidak memakai Android `BiometricPrompt` untuk identifikasi member.
- Alasan: API hanya memverifikasi biometric enrollment milik perangkat dan tidak menyediakan 1:N member identification.

## D-003 — Vendor abstraction

- Status: Accepted
- Keputusan: SDK fingerprint berada di balik `FingerprintScanner` adapter.
- Alasan: SDK, ABI, lisensi, template, dan lifecycle USB berbeda antar-vendor.

## D-004 — Sumber keputusan akses

- Status: Accepted
- Keputusan: backend mengevaluasi membership dan entitlement setelah fingerprint match.
- Alasan: template match membuktikan kandidat identitas, bukan status paket/cabang/waktu.

## D-005 — Tenant model

- Status: Accepted with review
- Keputusan: single-company first, tenant-ready data model.
- Alasan: mengurangi kompleksitas go-live tanpa menutup kemungkinan SaaS.

## D-006 — Pembayaran cash

- Status: Accepted
- Keputusan: tidak ada payment gateway; staf hanya mengonfirmasi pembayaran tunai untuk mengubah status membership.
- Alasan: scope bisnis saat ini tidak membutuhkan transaksi digital.

## D-007 — Fingerprint spike

- Status: Proposed
- Keputusan: SecuGen diuji pertama, lalu Futronic; HID hanya bila dukungan Android modern dikonfirmasi.
- Exit: hardware/SDK/license tersedia dan test plan lulus.

## D-008 — Template storage

- Status: Open
- Opsi: on-device, central biometric service, atau terminal vendor.
- Kriteria: security, revocation, offline, 1:N performance, privacy, license, dan operational recovery.
