# Lifecycle dan Status Member

## Dua lapisan status

`member_status` menjelaskan hubungan orang dengan gym. `membership_status` menjelaskan satu kontrak/paket. Satu member bisa memiliki banyak membership historis, tetapi sistem menghitung satu status member efektif.

## Lifecycle utama

`LEAD` → `REGISTERED` → `ACTIVE` → `INACTIVE` → `ACTIVE` kembali melalui reaktivasi.

Jalur lain mencakup trial, scheduled membership, freeze, grace period, suspension, cancel, expiry, dan ban.

## Aktivasi

Aktivasi hanya bila:

- Identitas/kontak minimum lengkap.
- Required consent dan waiver masih valid.
- Cash sudah dikonfirmasi staf atau paket memang tidak berbayar.
- Tanggal mulai sudah tiba.
- Tidak ada blokir keamanan/compliance.
- Paket dan cabang masih tersedia.

Aktivasi menyimpan actor (`SYSTEM` atau user), waktu proses, tanggal efektif, sumber transaksi, dan alasan bila manual.

## “Member sejak”

- Gunakan `first_activated_at` untuk label “Member sejak”.
- Gunakan `current_active_since` untuk masa aktif berkelanjutan terbaru.
- Gunakan `membership_started_at` untuk paket tertentu.
- Jangan menimpa tanggal lama saat renewal atau upgrade.

## Renewal

- Renewal memperpanjang atau membuat periode baru sesuai model kontrak.
- Harga renewal mengikuti price lock atau price book efektif.
- Bila pembayaran gagal, masuk retry/grace/past due sesuai policy.
- Callback payment atau scheduler yang berulang tidak boleh membuat duplikasi.

## Expiry dan grace

Expiry job menutup entitlement setelah batas waktu lokal. Grace period harus memiliki tanggal akhir dan akses yang eksplisit. Setelah grace habis, status menjadi `PAST_DUE`, `SUSPENDED`, atau `EXPIRED` sesuai policy.

## Suspension dan ban

Suspension sementara memiliki alasan, tanggal review, dan approver. Ban adalah tindakan serius, hanya role tertentu, menyimpan bukti/referensi insiden, dan memiliki proses appeal. Staf kiosk hanya menerima keputusan akses, bukan detail sensitif alasan.

## Timeline wajib

Setiap transisi mencatat `from_status`, `to_status`, `effective_at`, `recorded_at`, `actor`, `reason_code`, `notes`, `source`, dan `correlation_id`.
