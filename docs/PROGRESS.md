# Progress Pengembangan Gym Multi-Cabang

Terakhir diperbarui: 15 September 2026

## Status keseluruhan

| Area | Status | Progres | Catatan |
|---|---|---:|---|
| Discovery awal | Berjalan | 75% | Baseline selesai; menunggu validasi bisnis dan perangkat fisik |
| Dokumentasi produk | Selesai | 100% | Blueprint awal tersedia dalam 60 dokumen |
| Keputusan arsitektur | Berjalan | 90% | Go modular monolith, React/Vite, dan PostgreSQL dikunci; deployment belum dipilih |
| Prototype fingerprint | Berjalan | 58% | Mock scanner sudah terhubung ke access API; hardware dan 1:N belum diuji |
| UI/UX web | Berjalan | 68% | Admin shell responsive memiliki halaman login, member, staf, dan kehadiran |
| Backend/API | Berjalan | 88% | Access policy, device auth, visit, idempotensi, dan anti-passback melengkapi domain sebelumnya |
| Web member dan admin | Berjalan | 71% | Kehadiran lintas cabang dan daftar visit kini tersedia di samping modul fase 1–7 |
| Android kiosk | Berjalan | 55% | Mock scanner memakai Go access API nyata; hardware dan offline queue belum diintegrasikan |
| Testing dan deployment | Berjalan | 31% | Go/web/Android test, lint, build, dan smoke end-to-end lulus; CI/deployment belum ada |

> Persentase di atas menunjukkan kesiapan tiap area, bukan estimasi waktu proyek.

## Keputusan yang sudah dikunci

- [x] Sistem utama berbasis web.
- [x] Web digunakan oleh member, front desk, trainer, admin cabang, admin multi-cabang, dan superadmin.
- [x] Android tahap awal hanya digunakan sebagai kiosk fingerprint di cabang.
- [x] Sistem dirancang untuk satu brand/tenant dengan banyak region dan cabang, serta siap dikembangkan menjadi multi-tenant.
- [x] `Member`, `Membership`, `CashConfirmation`, dan `Visit` merupakan objek yang berbeda.
- [x] Status aktif member dihitung dari membership dan aturan akses, bukan boolean manual tanpa riwayat.
- [x] Sistem menyimpan `first_activated_at`, `current_active_since`, tanggal mulai, dan tanggal berakhir secara terpisah.
- [x] Semua tindakan sensitif menggunakan permission, scope cabang, alasan, dan audit trail.
- [x] Fingerprint bukan satu-satunya metode akses; harus ada fallback yang layak.
- [x] Raw fingerprint image tidak boleh disimpan setelah proses ekstraksi template.
- [x] Pembayaran hanya cash/manual confirmation; aplikasi tidak memproses uang atau payment gateway.
- [x] Backend menggunakan Go modular monolith.
- [x] Database production menggunakan PostgreSQL melalui repository abstraction.
- [x] Autentikasi memakai session cookie HttpOnly, CSRF, dan MFA TOTP; header identity dihapus.

## Dokumentasi yang sudah selesai

### Fondasi

- [x] Visi dan ruang lingkup.
- [x] Persona dan role.
- [x] Matriks hak akses dan scope.
- [x] Istilah, status, dan tanggal penting.
- [x] Aturan bisnis lintas modul.

### Member dan membership

- [x] Registrasi dan onboarding.
- [x] Profil dan bio member.
- [x] Lifecycle dan status member.
- [x] Paket membership dan entitlement.
- [x] Freeze, cancel, expiry, renewal, dan reactivation.
- [x] Consent, waiver, dan dokumen biometrik.

### Operasional

- [x] Manajemen multi-cabang.
- [x] Check-in dan kehadiran.
- [x] Kelas, booking, waitlist, dan no-show.
- [x] Personal trainer dan sesi PT.
- [x] Staf, role, assignment, dan shift.
- [x] Fasilitas, alat, dan maintenance.
- [x] Insiden, tiket, dan layanan member.

### Komersial

- [x] Status cash, kuitansi, reversal, dan rekonsiliasi catatan kas.
- [x] Promosi, voucher, dan referral.
- [x] Lead, trial, dan sales funnel.
- [x] Produk tambahan, POS, dan inventory.

### Portal dan dashboard

- [x] Portal web member.
- [x] Workspace front desk.
- [x] Workspace trainer.
- [x] Dashboard admin cabang.
- [x] Dashboard admin multi-cabang.
- [x] Konsol superadmin.

### Analytics

- [x] Dashboard eksekutif.
- [x] Kehadiran dan kapasitas.
- [x] Retensi dan churn.
- [x] Pendapatan dan keuangan.
- [x] Product engagement.

### Teknis dan delivery

- [x] Arsitektur sistem awal.
- [x] Model domain dan data.
- [x] Kontrak API dan domain event.
- [x] Android fingerprint kiosk.
- [x] Offline sync dan fallback akses.
- [x] Keamanan dan privasi.
- [x] Audit dan observability.
- [x] Notifikasi dan komunikasi.
- [x] Roadmap implementasi.
- [x] Acceptance criteria.
- [x] Backlog lanjutan.

## Pekerjaan berikutnya

### Milestone 0 — Discovery dan prototype

- [x] Tentukan nama produk dan identitas brand sementara: `GymOps` sebagai codename.
- [x] Tentukan arah tenancy awal: single-company first, tenant-ready.
- [x] Buat inventaris paket membership dan edge case awal; menunggu harga/rule bisnis nyata.
- [x] Buat baseline role serta batas approval; menunggu persetujuan owner.
- [x] Kunci pembayaran cash/manual confirmation; payment gateway dihapus dari scope.
- [x] Pilih tiga kandidat scanner Android: SecuGen, Futronic, dan HID.
- [ ] Dapatkan dokumentasi SDK, contoh aplikasi, dan lisensi vendor.
- [x] Buat proof of concept mock untuk scanner adapter dan state machine kiosk.
- [ ] Integrasikan hardware untuk enrollment dan 1:N fingerprint matching.
- [ ] Uji latency, false acceptance, false rejection, liveness, dan kualitas jari.
- [ ] Tentukan strategi penyimpanan template biometrik.
- [ ] Review legal, consent, privasi, dan retensi data biometrik.

### Milestone 1 — Desain sistem

- [x] Pilih stack frontend web: React, TypeScript, Vite, dan CSS design tokens.
- [x] Pilih stack backend: Go modular monolith dengan repository abstraction dan PostgreSQL.
- [ ] Tentukan strategi deployment, domain, storage, email, dan monitoring.
- [ ] Buat ERD versi pertama.
- [x] Buat OpenAPI/API contract versi pertama (`docs/delivery/openapi.yaml`, 48 operasi).
- [x] Buat sitemap untuk setiap role.
- [ ] Buat wireframe alur P0.
- [x] Definisikan design system dan responsive breakpoints.
- [ ] Siapkan Git repository, branching, environment, dan CI. Workflow CI (`.github/workflows/ci.yml`: server, integration Postgres, web, android) dan integration test tersedia; `git init`/push belum dijalankan.

### Milestone 2 — Foundation

- [x] Authentication admin/staf berbasis session; login member belum dikerjakan.
- [x] MFA TOTP untuk staf/admin dengan provisioning per akun.
- [ ] Tenant, region, cabang, dan jam operasional. Foundation cabang tersedia (in-memory dan PostgreSQL).
- [ ] RBAC, scope cabang, dan approval framework. Manajemen staf, enforcement scope, dan approval (cash reversal) tersedia; framework approval umum masih terbatas satu tipe.
- [x] Audit trail cash confirmation persistent di PostgreSQL; cakupan audit lain menyusul.
- [x] Registrasi member foundation dan profil 360° (timeline dan riwayat cash) tersedia.
- [x] Consent dan document versioning dengan re-consent dan audit; upload berkas belum ada.
- [x] Katalog paket membership dengan durasi dan harga referensi; price book bertingkat belum ada.

### Milestone 3 — Membership dan cash confirmation

- [x] Membership foundation dan status pending cash.
- [x] Konfirmasi cash dan nomor kuitansi/catatan opsional.
- [x] Aktivasi membership otomatis dan idempotent setelah cash confirmation.
- [x] Renewal manual, expiry otomatis, dan grace policy.
- [x] Freeze, cancellation, dan reactivation dengan audit per transisi.
- [x] Cash reversal append-only dengan approval dan separation of duties.
- [ ] Notifikasi transaksi.

### Milestone 4 — Fingerprint dan attendance

- [x] Registrasi perangkat Android di API dan seed development; UI pairing/provisioning menyusul.
- [ ] Kiosk mode dan auto-start.
- [ ] Enrollment fingerprint oleh staf.
- [ ] Fingerprint matching dengan threshold teruji. Model band (ACCEPT/REVIEW/REJECT) dan analisis FAR/FRR/EER (`internal/matching`, `cmd/matchsim`) selesai dan teruji pada data simulasi; matching hardware, liveness, dan kalibrasi lapangan menunggu scanner.
- [x] Access policy evaluation di backend untuk device, member, periode, entitlement cabang, dan match band.
- [x] Check-in, visit, dan anti-passback; workflow koreksi menyusul.
- [ ] Fallback manual/OTP/QR sementara.
- [ ] Offline entitlement cache dan event queue.
- [x] Idempotensi event online; offline reconciliation menyusul.
- [ ] Device health, remote revoke, dan version policy.

### Milestone 5 — Operasional dan analytics

- [x] Dashboard admin cabang dan multi-cabang (halaman Analitik: metrik + perbandingan cabang sesuai scope).
- [x] Kelas, booking, waitlist, dan attendance kelas (kapasitas → waitlist, promosi otomatis saat batal, attendance/no-show).
- [x] Trainer dan paket PT (katalog paket PT + penjadwalan sesi trainer dengan status selesai/no-show/batal).
- [x] Staf dan shift (manajemen staf dari fase 3 + penjadwalan shift per cabang dengan scope dan pembatalan).
- [ ] Tiket, insiden, dan fasilitas.
- [ ] Sales funnel, promo, dan referral.
- [x] Dashboard kehadiran, revenue, retensi, dan churn (endpoint `/analytics` + tren revenue 6 bulan & kunjungan 14 hari).
- [x] Export CSV (member/cash/kunjungan) dan data-quality monitoring; penjadwalan export otomatis menyusul.

## Blocker dan risiko aktif

| Risiko | Dampak | Status | Mitigasi berikutnya |
|---|---|---|---|
| Scanner fingerprint belum dipilih | Android kiosk belum dapat dikembangkan penuh | Terbuka | Lakukan proof of concept beberapa vendor |
| SDK vendor mungkin hanya mendukung perangkat tertentu | Risiko lock-in dan biaya migrasi | Terbuka | Uji compatibility dan kontrak lisensi sejak awal |
| Built-in fingerprint Android tidak mendukung identifikasi banyak member | Tidak dapat dipakai sebagai scanner kiosk 1:N | Diketahui | Gunakan scanner eksternal atau terminal khusus |
| Aturan paket nyata belum difinalisasi | Harga/aturan katalog masih placeholder | Terbuka | Katalog paket sudah dapat dikelola; tinggal isi paket dan harga nyata dari owner |
| Kebijakan biometrik belum direview | Risiko privasi dan compliance tinggi | Terbuka | Review legal/privacy sebelum pilot produksi |
| Repository PostgreSQL belum diuji terhadap database nyata di CI | Regresi persistence bisa lolos | Terbuka | Tambah integration test dan migrasi berversi di pipeline |
| Login dan self-registration member belum ada | Member belum dapat mengakses portal sendiri | Terbuka | Tambah autentikasi member dan alur self-service |
| Perubahan akun staf belum masuk audit trail persistent | Jejak administrasi belum lengkap | Terbuka | Simpan event administrasi staf ke audit store |
| Autentikasi belum memiliki rate limit dan lockout | Rentan brute force di production | Terbuka | Tambah rate limit login, lockout, dan audit autentikasi |

## Target MVP

MVP dianggap siap pilot ketika:

- [x] Member dapat didaftarkan melalui web admin; self-registration belum tersedia.
- [x] Admin dapat melihat status member, “member sejak”, paket, timeline, dan riwayat cash.
- [x] Konfirmasi cash mengaktifkan membership tepat satu kali (in-memory maupun PostgreSQL).
- [ ] Front desk dapat melakukan enrollment fingerprint dengan consent.
- [x] Kiosk mock dapat mengenali subject dan meminta keputusan akses dari backend.
- [x] Check-in valid tercatat tanpa duplikasi.
- [ ] Member yang tidak dapat memakai fingerprint mempunyai fallback.
- [ ] Admin cabang hanya dapat mengakses cabangnya.
- [ ] Admin multi-cabang hanya dapat mengakses kumpulan cabang yang ditugaskan.
- [ ] Superadmin dapat mengelola policy dan melihat audit lintas cabang.
- [ ] Dashboard dasar menampilkan active member, visits, revenue, expiry, dan retention.
- [ ] Backup, monitoring, audit, serta prosedur incident tersedia.

## Riwayat pembaruan

| Tanggal | Perubahan |
|---|---|
| 15 September 2026 | Blueprint dokumentasi awal dibuat |
| 15 September 2026 | Scope dikoreksi menjadi web-based dengan Android khusus fingerprint kiosk |
| 15 September 2026 | Progress tracker pertama dibuat |
| 15 September 2026 | Discovery baseline, alur cash, shortlist fingerprint, threat model, dan test plan dibuat |
| 15 September 2026 | Android kiosk mock POC berhasil menjalankan unit test dan build APK debug |
| 15 September 2026 | Android lint bersih dan smoke test sukses pada emulator Android 17/API 37 |
| 15 September 2026 | Payment gateway dihapus dari scope; backend dikunci menggunakan Go |
| 15 September 2026 | Go API dan web admin foundation selesai: dashboard, member, registrasi, serta aktivasi cash end-to-end |
| 15 September 2026 | Go test/vet, web test/build, dan browser smoke test lulus |
| 15 September 2026 | Session auth, MFA TOTP, dan CSRF menggantikan header identity development |
| 15 September 2026 | Repository PostgreSQL, migrasi core, `cmd/dbcheck`, dan profil member 360° ditambahkan |
| 15 September 2026 | Web admin memperoleh halaman login, langkah MFA, dan logout |
| 15 September 2026 | User store persistent, manajemen staf (role/scope/aktivasi/MFA), dan halaman Staf superadmin ditambahkan |
| 15 September 2026 | Membership lifecycle (renewal, freeze/unfreeze, cancel, reactivation, expiry+grace) dengan audit per transisi dan aksi di halaman member |
| 15 September 2026 | Cash reversal append-only dengan approval, separation of duties, halaman Persetujuan, dan audit `cash.reversed` |
| 15 September 2026 | Katalog paket (durasi + harga referensi) menggantikan paket hardcoded; registrasi/renewal tervalidasi katalog, halaman Paket superadmin |
| 15 September 2026 | Consent & document versioning: dokumen berversi, re-consent otomatis, panel consent member, halaman Dokumen, audit `consent.recorded` |
| 15 September 2026 | Fingerprint access fase 8: device bearer auth, backend policy, visit, anti-passback, Android HTTP gateway, dan halaman Kehadiran web |
| 15 September 2026 | Kontrak OpenAPI (`openapi.yaml`) dan CI (`.github/workflows/ci.yml`) + integration test Postgres ditambahkan |
| 15 September 2026 | Threshold matching software: paket `matching` (band + FAR/FRR/EER), `cmd/matchsim`, dan metodologi uji ambang |
| 15 September 2026 | Analitik operasional: endpoint `/analytics` (retensi, churn, revenue, kehadiran, perbandingan cabang) dan halaman Analitik web |
| 16 September 2026 | Penjadwalan shift: domain `Shift`, endpoint `/shifts` + `/staff/assignable`, dan halaman Shift web dengan navigasi mingguan |
| 16 September 2026 | Personal trainer: katalog paket PT, sesi PT (`/pt-packages`, `/pt-sessions`, `/trainers`), dan halaman Personal Trainer web |
| 16 September 2026 | Kelas & booking: `/classes` + `/class-bookings`, kapasitas→waitlist dengan promosi transaksional, attendance, dan halaman Kelas web |
| 16 September 2026 | Export CSV (`/exports`) dan monitoring kualitas data (`/data-quality`) dengan halaman Laporan web |
