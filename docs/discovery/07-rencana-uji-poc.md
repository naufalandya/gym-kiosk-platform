# Rencana Uji POC Fingerprint

## Tujuan

Membuktikan scanner dan SDK dapat digunakan untuk enrollment serta identifikasi member secara cepat, stabil, dan aman pada Android target.

## Tahap A — Mock adapter

- Uji state siap, capture, matching, granted, denied, retry, dan bantuan.
- Pastikan scan paralel ditolak dan hasil lama dibersihkan.
- Uji timeout, device disconnected, dan backend unavailable.
- Tidak memakai data biometrik nyata.

## Tahap B — Hardware integration

- Deteksi USB attach/detach dan permission.
- Initialize/close SDK berulang tanpa crash/leak.
- Capture quality untuk jari normal, kering, basah, dan posisi buruk.
- Ekstraksi template serta verifikasi 1:1.
- Enrollment dari beberapa sampel.
- Duplicate enrollment check.

## Tahap C — 1:N

- Dataset 1k, 10k, 50k, 100k, dan target maksimum.
- Ukur P50/P95/P99 latency dan memory.
- Uji genuine/impostor pairs untuk FAR/FRR.
- Uji ambiguous candidate dan no-match.
- Uji database update, revoke, serta re-enrollment.

## Tahap D — Reliability

- 1.000 scan berulang.
- App/background/restart/reboot.
- Cabut/pasang USB saat capture.
- Offline/online flapping.
- Storage hampir penuh dan clock drift.
- Android kiosk/lock task dan remote revoke.

## Tahap E — User test

- Member baru dan staf dengan variasi usia/kondisi jari yang wajar.
- Waktu enrollment, scan attempts, fallback, dan kepuasan.
- Jangan menyimpan nama asli di dataset laporan; gunakan participant ID.
- Consent khusus POC dan penghapusan template setelah studi.

## Target awal

| Metrik | Target gate awal |
|---|---:|
| Capture + identification P95 | < 1,5 detik |
| End-to-end access decision P95 | < 2 detik |
| Crash-free scan session | > 99,5% selama POC |
| Duplicate attendance | 0 pada test idempotency |
| Raw image tersisa setelah flow | 0 |
| Fallback tersedia | 100% skenario failure |

Threshold FAR/FRR tidak ditentukan tanpa data uji dan risk owner. Vendor default tidak otomatis diterima.

## Evidence

Simpan device/OS/SDK version, scenario ID, pseudonymous participant, timestamps, quality, score band, latency, outcome, retry, serta error code. Pisahkan artefak uji sensitif dari repository.

