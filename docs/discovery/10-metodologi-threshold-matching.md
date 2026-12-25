# Metodologi Threshold Matching Fingerprint

Status: bagian software dari Milestone 4 "Fingerprint matching dengan threshold
teruji" yang dapat dikerjakan sebelum hardware/SDK vendor tersedia.

## Latar

Matcher 1:N vendor menghasilkan skor kemiripan per kandidat. Keputusan
operasional (terima / tinjau manual / tolak) adalah kebijakan sistem, bukan
kebijakan scanner. Bagian ini dapat dirancang, diuji, dan dikunci lebih dulu;
saat scanner dipilih, skor asli tinggal dimasukkan ke fungsi yang sama.

Skor dinormalisasi ke rentang `0..100` (semakin tinggi semakin mirip).

## Model band

`internal/matching.Policy` mendefinisikan dua ambang:

- `ACCEPT` bila `score >= acceptThreshold` — cocok dengan keyakinan tinggi.
- `REVIEW` bila `reviewThreshold <= score < acceptThreshold` — perlu verifikasi
  manual atau fallback (OTP/QR) sebelum akses diberikan.
- `REJECT` bila `score < reviewThreshold` — tidak cocok.

Band `REVIEW` memberi zona aman: kasus ambigu tidak langsung diterima maupun
ditolak, melainkan diarahkan ke jalur fallback yang sudah ada.

## Metrik

- **FAR** (false accept rate): proporsi perbandingan impostor yang skornya di
  atas/di ambang — orang salah diterima. Ini metrik keamanan utama.
- **FRR** (false reject rate): proporsi perbandingan genuine yang skornya di
  bawah ambang — member sah ditolak. Ini metrik kenyamanan.
- **EER** (equal error rate): titik ambang saat FAR ≈ FRR; indikator ringkas
  kualitas pemisahan skor.

FAR menurun dan FRR meningkat seiring ambang naik; keduanya trade-off.

## Alat: `cmd/matchsim`

`matchsim` membangun dua distribusi skor (genuine dan impostor) dari normal
ter-clamp, lalu menyapu ambang dan melaporkan FAR/FRR, EER, serta policy yang
disarankan untuk target FAR tertentu.

```powershell
cd server
go run ./cmd/matchsim -genuine-mean 82 -impostor-mean 28 -target-far 0.001
```

Semua deterministik terhadap `-seed`, sehingga hasil dapat direproduksi dan
diuji. Fungsi inti berada di `internal/matching` dan memiliki unit test untuk
klasifikasi band, monotonisitas FAR/FRR, EER pada data terpisah, pencarian
ambang untuk target FAR, dan rekomendasi policy.

## Kriteria penerimaan (menunggu data nyata)

Angka final ditetapkan setelah pengujian dengan scanner nyata; target awal:

- FAR pada ambang operasi `<= 0.1%` (dapat lebih ketat untuk cabang sensitif).
- FRR pada ambang operasi `<= 3%` agar antrean front desk tetap wajar.
- Band `REVIEW` menampung kasus ambigu ke fallback, bukan menaikkan FAR.
- Ambang dikonfigurasi per cabang bila kualitas perangkat berbeda.

## Yang masih menunggu hardware

- Distribusi skor nyata (genuine/impostor) dari SDK vendor terpilih.
- Uji liveness/anti-spoof, kualitas jari, latency 1:N pada populasi besar.
- Kalibrasi ulang ambang dengan data lapangan dan pemantauan drift.

Saat data tersedia, ganti `SimulateScores` dengan sampel nyata; seluruh analisis
FAR/FRR/EER dan pemilihan policy tidak berubah.
