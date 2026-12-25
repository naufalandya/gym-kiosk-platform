# Laporan Verifikasi Fase Awal

Tanggal: 15 September 2026

## Environment

- Android Studio: 2026.1.1.
- Android Gradle Plugin: 9.2.0, dipilih karena merupakan batas versi yang didukung Studio tersebut.
- Gradle Wrapper: 9.4.1.
- Java toolchain: Android Studio JBR, Java 21 runtime dengan bytecode target 17.
- Compile/target SDK: Android API 37.
- Minimum SDK: Android API 28.
- Emulator: Pixel 10 Pro, Android 17/API 37.

## Hasil build

Command:

```powershell
$env:ANDROID_HOME = "$env:LOCALAPPDATA\Android\Sdk"
$env:JAVA_HOME = "C:\Program Files\Android\Android Studio\jbr"
.\gradlew.bat test lintDebug assembleDebug
```

Hasil:

- Build: sukses.
- Unit test: 2 test, 0 failure, 0 error, 0 skipped.
- Android lint: `No issues found`.
- APK debug: `android-kiosk/app/build/outputs/apk/debug/app-debug.apk`.
- Ukuran APK saat verifikasi: 2.716.222 byte.
- SHA-256 saat verifikasi: `A462464957AA4502A5F5A37FFB81D967ABC8FC620E4357086B2FEE19CF4B3925`.

Hash berubah bila source/build berubah dan bukan release signature.

## Smoke test

- APK berhasil di-install ke emulator API 37.
- `MainActivity` berhasil cold-start.
- Proses aplikasi aktif dan activity menjadi `topResumedActivity`.
- UI hierarchy menemukan action `Mulai scan`.
- Mock scanner mengembalikan subject aktif.
- Mock access gateway mengembalikan akses granted.
- UI menampilkan status berhasil, nama depan saja, serta membership ringkas.
- State otomatis kembali ke ready setelah result display window.
- System-bar inset diuji dan logo tidak lagi bertabrakan dengan status bar.

## Security baseline yang terverifikasi secara statis

- Cleartext traffic dimatikan.
- Android backup dan device transfer mengecualikan seluruh data aplikasi.
- App siap di-allowlist untuk lock task mode.
- USB Host dideklarasikan tetapi tidak diwajibkan agar mock POC dapat berjalan di emulator.
- Tombol scenario simulator hanya tampil pada debug build.
- Source POC tidak menyimpan raw image atau template biometrik nyata.
- SDK vendor binary dan folder biometric-data diabaikan dari version control.

## Belum terverifikasi

- USB permission dan hot-plug scanner fisik.
- Capture quality, template extraction, dan secure buffer cleanup.
- 1:1/1:N matching serta FAR/FRR.
- Liveness dan anti-spoof.
- Enrollment member nyata dan duplicate enrollment.
- Backend API, TLS/device credential, offline queue, dan reconciliation.
- Device-owner provisioning dan lock task penuh.
- Accessibility test dengan TalkBack pada perangkat fisik.

## Kesimpulan

Mock POC layak menjadi shell integrasi SDK vendor. Fase 0 belum dapat dinyatakan selesai sampai scanner fisik, SDK/license, 1:N matching, serta privacy/legal gate tersedia dan diuji.

