# GymOps Android Fingerprint Kiosk POC

Prototype ini menguji state machine kiosk tanpa menyimpan atau memproses biometrik nyata. Scanner saat ini adalah `MockFingerprintScanner`, sementara keputusan akses sudah diminta ke Go backend melalui `HttpAccessGateway`.

## Yang sudah tersedia

- Adapter `FingerprintScanner` untuk isolasi SDK vendor.
- Contract enrollment dan identification.
- Mock scanner dengan skenario aktif, expired, no-match, poor quality, dan disconnect.
- HTTP access gateway yang mengirim event idempotent ke backend di background.
- UI kiosk dengan state siap, membaca, memeriksa, berhasil, ditolak, retry, dan bantuan.
- Accessibility live announcement dan touch target besar.
- Manifest USB Host, cleartext khusus debug emulator, backup disabled, dan lock-task-ready.
- Build debug memiliki tombol simulasi; release menyembunyikannya.

## Membuka project

1. Buka folder `android-kiosk` dari Android Studio.
2. Tunggu Gradle sync.
3. Pilih emulator/tablet Android API 28+.
4. Jalankan konfigurasi `app`.

## Build terminal

```powershell
$env:ANDROID_HOME = "$env:LOCALAPPDATA\Android\Sdk"
.\gradlew.bat test assembleDebug
```

## Integrasi vendor

Jangan menaruh SDK langsung di `MainActivity`. Buat adapter baru yang mengimplementasikan `FingerprintScanner`, lalu pilih implementation melalui composition root/build flavor. Binary vendor tidak boleh dikomit sebelum license dan checksum review.

Adapter production harus menangani USB permission, lifecycle, thread SDK, capture quality, extraction, matching, cancellation, attach/detach, error mapping, dan zeroization buffer.

## Menjalankan dengan backend

Jalankan Go API di port `8080` sebelum membuka build debug pada emulator. Build
debug memakai `10.0.2.2` untuk mengakses localhost host dan device demo
`device-jks-kiosk-01`. Token demo hanya untuk development; build release berisi
placeholder HTTPS yang wajib diganti melalui proses provisioning.

## Batas POC

- Belum terhubung ke scanner fisik.
- Belum melakukan 1:N matching.
- Belum memiliki provisioning token perangkat dan retry queue offline.
- Belum menyimpan encrypted offline queue.
- Belum menjadi device owner; lock task aktif hanya jika app telah di-allowlist.
- Hasil match scanner masih simulasi; status membership dan visit berasal dari backend.

Lihat [rencana uji POC](../docs/discovery/07-rencana-uji-poc.md) dan [shortlist fingerprint](../docs/discovery/05-shortlist-fingerprint.md).
