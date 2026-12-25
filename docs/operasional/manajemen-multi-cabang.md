# Manajemen Multi-Cabang

## Hierarki organisasi

`Tenant/Brand` → `Region/Area` → `Branch` → `Zone/Facility` → `Device`.

Satu admin dapat memiliki scope pada satu atau beberapa node. Setiap record operasional wajib memiliki tenant dan, bila relevan, branch.

## Master data cabang

- Kode unik, nama publik, status draft/active/temporarily_closed/closed.
- Alamat, geolocation, timezone, kontak, dan manager.
- Jam operasional reguler dan pengecualian hari libur.
- Tier, kapasitas, gender/access restrictions bila sah dan diperlukan.
- Fasilitas, studio, locker, parking, dan accessibility feature.
- Price book, kebijakan konfirmasi cash, dan cost center opsional.
- Device kiosk fingerprint serta health status.

## Policy lintas cabang

- Home club only, daftar cabang, branch tier, atau all-club.
- Batas kunjungan cabang non-home dan surcharge bila ada.
- Jam akses per paket dan cabang.
- Kelas yang dapat di-book oleh member cabang lain.
- Revenue attribution untuk pembelian dan pemakaian lintas cabang.
- Transfer home branch, cooling period, dan approval.

## Template dan override

HQ membuat template jam, class type, paket, role, reason code, dan notification. Cabang hanya dapat override field yang dibuka. Layar konfigurasi harus menunjukkan nilai efektif, sumber nilai, dan dampak sebelum publish.

## Lifecycle cabang

1. Draft dan lengkapi konfigurasi.
2. Assign manager, staf, perangkat, price book, dan tax profile.
3. Uji check-in, payment, dan notification.
4. Activate dengan tanggal go-live.
5. Temporary closure mengatur booking, penyesuaian masa membership, dan komunikasi.
6. Permanent closure memerlukan migrasi member, penutupan rekap cash, dan retensi histori.

## Data isolation

Admin cabang tidak dapat melihat cabang lain kecuali diberi scope. Member lintas cabang hanya tampil pada saat ada kebutuhan operasional, dengan field minimum. Semua report mencantumkan filter branch dan timezone.
