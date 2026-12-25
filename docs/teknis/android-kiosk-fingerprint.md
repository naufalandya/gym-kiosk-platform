# Android Kiosk Fingerprint

## Tujuan

Aplikasi Android berfungsi sebagai terminal kehadiran di cabang. Member menempelkan jari, perangkat menemukan identitas biometrik, backend memeriksa hak akses, lalu mencatat check-in atau menampilkan alasan penolakan.

## Batasan Android yang wajib dipahami

`BiometricPrompt` dan sensor fingerprint bawaan ponsel hanya mengonfirmasi bahwa pengguna adalah salah satu biometrik yang sudah didaftarkan ke perangkat. API tersebut tidak memberikan template fingerprint, ID jari, atau kemampuan mencari seorang member dari ribuan data. Karena itu, built-in fingerprint tidak cocok untuk kiosk multi-member.

Kiosk multi-member harus memakai salah satu opsi berikut:

1. Tablet/terminal Android dengan scanner fingerprint khusus dan SDK vendor yang mendukung enrollment serta 1:N matching.
2. Scanner USB yang kompatibel dengan Android USB Host dan memiliki SDK resmi.
3. Terminal biometrik mandiri yang mengirim event ke backend melalui API/webhook.

Pemilihan perangkat harus diprototipekan sebelum pengembangan penuh karena SDK, lisensi, kapasitas template, kecepatan matching, dan dukungan versi Android berbeda-beda.

## Mode operasi

- **Enrollment mode**: hanya staf berwenang; identitas member diverifikasi sebelum merekam template.
- **Check-in mode**: layar kiosk terkunci pada aplikasi, melakukan capture, matching, lalu validasi ke backend.
- **Admin device mode**: pairing perangkat, diagnosis sensor, sinkronisasi, dan rotasi credential.
- **Offline degraded mode**: memakai cache entitlement terbatas dan mengantre event untuk sinkronisasi.

## Alur enrollment

1. Staf login atau melakukan step-up authentication.
2. Cari member dengan nomor member/telepon dan verifikasi identitas.
3. Sistem memastikan consent biometrik aktif.
4. Ambil beberapa sampel jari sesuai kualitas minimum SDK.
5. SDK membuat template; raw image segera dibuang.
6. Simpan template terenkripsi pada lokasi sesuai arsitektur vendor.
7. Catat jenis jari, versi algoritma, device, operator, waktu, dan quality score.
8. Uji verifikasi sekali sebelum enrollment dinyatakan berhasil.

## Alur check-in

1. Kiosk menangkap fingerprint dan melakukan liveness/quality check jika didukung.
2. Matcher menghasilkan kandidat beserta score.
3. Jika score tidak memenuhi threshold, jangan menebak; minta ulang atau fallback.
4. Backend mengevaluasi member, membership, cabang, jam, anti-passback, dan kapasitas.
5. Kiosk menampilkan hasil tanpa membocorkan data pribadi berlebihan.
6. Event attendance disimpan dengan device ID, branch ID, match method, score band, dan policy result.

## Fallback

- Cari nomor member oleh front desk dan lakukan verifikasi foto/identitas.
- PIN sekali pakai ke nomor terverifikasi.
- QR sementara yang diterbitkan front desk.
- Override beralasan oleh role berwenang.

Fingerprint tidak boleh menjadi satu-satunya jalan masuk, terutama bagi member dengan disabilitas, jari terluka, kualitas sidik jari buruk, atau yang mencabut consent.

## Keamanan perangkat

- Android kiosk mode/lock task, auto-start setelah reboot, dan blokir aplikasi lain.
- Device registration dan credential unik per terminal; jangan memakai API key global.
- TLS, certificate pinning bila operasional mampu mengelola rotasi, dan encrypted storage.
- Remote revoke, health heartbeat, app version policy, dan tamper signal.
- Tidak menampilkan template, raw image, email lengkap, telepon lengkap, atau data pembayaran.
- Log lokal dibatasi, dienkripsi, dan memiliki retensi pendek.

## Data biometrik

- Utamakan template, bukan gambar sidik jari mentah.
- Pisahkan penyimpanan template dari data profil langsung.
- Template dienkripsi dengan key terkelola dan versioned.
- Tentukan apakah matching dilakukan on-device, di server biometrik, atau di terminal vendor.
- Hapus/revoke template saat consent dicabut sesuai kewajiban hukum dan policy retensi.
- Migrasi algoritma memerlukan re-enrollment bila template tidak kompatibel.

## Kriteria penerimaan minimum

- Identifikasi dan keputusan check-in normal selesai dalam target 2 detik.
- Scan berulang tidak membuat dua visit.
- Kiosk tidak mengizinkan akses bila backend menolak.
- Event offline tersinkron tanpa duplikasi.
- Salah satu perangkat yang dicabut aksesnya tidak dapat mengirim event baru.
- Raw fingerprint image tidak tersimpan setelah proses capture.

