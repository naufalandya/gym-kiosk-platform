# Shortlist Perangkat Fingerprint

Status: shortlist untuk proof of concept; belum ada perangkat yang dinyatakan production-ready.

## Rekomendasi urutan uji

1. **SecuGen Hamster Pro V2 atau Pro 20** dengan FDx SDK Pro for Android.
2. **Futronic FS80H/FS81H** sebagai pembanding USB Android.
3. **HID DigitalPersona** hanya bila vendor dapat membuktikan dukungan Android modern dan memberikan SDK yang kompatibel.

## SecuGen

Kelebihan dari dokumentasi resmi:

- FDx SDK Pro for Android menyediakan capture, extraction, Java support, template standar, score, dan 1:1 matching.
- Banyak reader USB didukung, termasuk Hamster Pro V2/10/20/30.
- Android memerlukan USB host/OTG.
- SecuSearch Pro merupakan produk 1:N terpisah; lisensi, deployment, kapasitas, dan Android compatibility perlu dikonfirmasi.

Risiko:

- SDK Android gratis yang dijelaskan terutama 1:1, sedangkan kiosk membutuhkan 1:N.
- Informasi minimum Android sangat lama; wajib uji Android versi perangkat target.
- Liveness, ARM ABI, distribusi library, dan lisensi 1:N belum dikunci.

Sumber resmi:

- [SecuGen SDK](https://secugen.com/products/sdk/)
- [SecuGen products dan SecuSearch Pro](https://secugen.com/products/)
- [Hamster Pro V2 specification](https://secugen.com/wp-content/uploads/SecuGenHamsterProV2_HUPx-AP_2405.pdf)

## Futronic FS80H/FS81H

Dokumen resmi menyebut USB driver/API untuk Android 3.1+ dengan USB Host serta demo program. Perlu meminta SDK Android terbaru dan memverifikasi template extraction, matching, 1:N, ABI, lisensi, dan dukungan Android target.

Sumber resmi:

- [Futronic FS80H/FS81H brochure](https://www.futronic-tech.com/futronic/attachment/upload/futronic/download/FS80H_81H_brochure_v3.pdf)

## HID DigitalPersona

SDK menyediakan capture, template extraction, dan matching, tetapi halaman developer resmi menyebut dukungan Android 5–9. Ini terlalu lama untuk langsung dipilih tanpa konfirmasi tertulis dan pengujian pada Android modern.

Sumber resmi:

- [HID DigitalPersona Developer Center](https://sdk.hidglobal.com/node/34864)
- [DigitalPersona SDK for Android](https://sdk.hidglobal.com/sites/default/files/dtk/eat-digitalpersona-sdk-android-ds-en_0.pdf)

## Matriks evaluasi

| Kriteria | Bobot |
|---|---:|
| Android target dan ABI support | 15% |
| 1:N matching 100k–200k template | 20% |
| FAR/FRR dan configurable threshold | 15% |
| Capture quality dan difficult fingers | 10% |
| Liveness/anti-spoof | 10% |
| SDK documentation/sample/support | 10% |
| Offline deployment dan encryption | 5% |
| Harga hardware/lisensi | 10% |
| Ketersediaan dan servis Indonesia | 5% |

## Pertanyaan wajib ke vendor

- Apakah 1:N berjalan on-device, server, atau produk tambahan?
- Kapasitas template dan P95 latency pada 100.000 serta 200.000 template?
- Versi Android, target SDK, USB permission, dan ABI yang didukung?
- Template format, interoperability, encryption, serta migration?
- FAR/FRR benchmark, liveness, dan duplicate enrollment detection?
- Royalty, per-device/server license, offline grace, dan production redistribution?
- SLA support, replacement, distributor, serta unit demo di Indonesia?

