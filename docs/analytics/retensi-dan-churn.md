# Analytics Retensi dan Churn

## Definisi

- **Logo/member retention**: persentase member awal cohort yang tetap aktif setelah periode tertentu.
- **Churn**: member yang kehilangan status aktif sesuai definisi observasi.
- **Voluntary churn**: cancel atas pilihan member.
- **Involuntary churn**: gagal bayar atau administrasi.
- **Reactivation**: member inactive kembali active.
- **At-risk**: sinyal risiko; bukan status faktual.

Denominator, tanggal observasi, grace treatment, freeze treatment, dan reactivation rule harus eksplisit.

## Cohort

Kelompokkan berdasarkan bulan aktivasi pertama, home branch, plan, acquisition source, sales owner, corporate/retail, atau campaign. Tampilkan survival curve bulan ke-1, 3, 6, 12.

## Leading indicators

- Belum first visit dalam N hari setelah aktivasi.
- Frekuensi kunjungan turun dibanding baseline pribadi.
- Days since last visit melewati threshold.
- Failed payment atau card expiring.
- Berulang kali no-show/late cancel.
- Ticket negatif atau unresolved.
- Tidak pernah memakai benefit utama.
- Membership mendekati expiry tanpa renewal.

## Risk score

Versi pertama sebaiknya rule-based dan dapat dijelaskan. Simpan faktor pemicu, score, waktu hitung, dan versi rule. Jangan membuat keputusan diskriminatif dari atribut sensitif.

## Intervention

Queue outreach dengan owner, next action, channel consent, offer yang diizinkan, outcome, dan holdout/control group bila mengukur efektivitas.

## Laporan

Retention curve, churn rate, reason mix, involuntary churn recovery, reactivation, saved cancellation, intervention conversion, dan incremental lift.

