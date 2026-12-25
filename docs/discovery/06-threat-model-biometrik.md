# Threat Model Biometrik

## Aset

- Fingerprint template dan subject reference.
- Mapping template ke member.
- Consent serta enrollment history.
- Device credential dan entitlement cache.
- Access attempt dan visit.
- SDK/vendor binary serta configuration threshold.

## Trust boundary

- Area publik di depan kiosk.
- Android device dan USB scanner.
- Local encrypted storage.
- Network cabang/internet.
- Backend API dan biometric matching service.
- Database/key management.
- Admin web dan vendor support channel.

## Ancaman dan kontrol

| Ancaman | Dampak | Kontrol awal |
|---|---|---|
| Jari palsu/replay sensor | Impersonation | Liveness, supervised fallback, anomaly review |
| False accept 1:N | Member salah dikenali | Threshold konservatif, score band, candidate review |
| False reject | Antrean/diskriminasi akses | Multi-sample enrollment dan fallback setara |
| Template dicuri | Credential permanen bocor | Encryption, separated linkage, key rotation, deletion |
| Raw image tersimpan/logged | Pelanggaran privasi tinggi | Memory-only capture, redaction, test artefact isolation |
| Device dicuri/rooted | Cache dan credential bocor | Keystore, managed device, integrity signal, remote revoke |
| USB device diganti | Capture/manipulasi | Device allowlist/serial attestation bila SDK mendukung |
| Event offline direplay | Attendance palsu | UUID, sequence, signature, idempotency, clock checks |
| Admin enrollment fraud | Identity takeover | Verified member, operator MFA, dual control sampling, audit |
| Template didaftarkan ke dua member | Fraud/duplikasi | Duplicate enrollment search dan adjudication queue |
| Vendor supply-chain compromise | App/device compromise | Hash/signature verification, pinned versions, SBOM/review |
| Insider mass export | Pelanggaran skala besar | No bulk template export, JIT access, alert, segregation |

## Privacy abuse cases

- Menggunakan fingerprint untuk tujuan lain tanpa consent baru.
- Menghubungkan attendance dengan pihak lain secara tidak sah.
- Menolak akses berbayar hanya karena member tidak consent biometrik.
- Menyimpan data lebih lama daripada tujuan awal.
- Menampilkan identitas atau alasan penolakan sensitif di layar publik.

## Security gates

- Tidak ada pilot member nyata sebelum consent dan fallback disetujui.
- Tidak ada production release sebelum raw image retention test lulus.
- Tidak ada offline grant sebelum revoke/cache-expiry test lulus.
- Tidak ada 1:N production sebelum FAR/FRR dan threshold ditandatangani owner risiko.
- Tidak ada vendor SDK tanpa license review dan checksum/source verification.

