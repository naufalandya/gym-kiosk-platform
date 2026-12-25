# Ringkasan Fase 0

## Outcome

Fase awal mengubah blueprint menjadi keputusan yang dapat diuji. Nama kerja sementara adalah **GymOps**; nama ini bukan keputusan branding final.

## Keputusan awal

- Sistem dibangun untuk satu perusahaan/brand terlebih dahulu, tetapi seluruh data inti membawa `tenant_id` agar siap SaaS.
- Produk utama adalah web responsif.
- Android khusus kiosk fingerprint di cabang.
- Kiosk memakai scanner eksternal/dedicated, bukan sensor bawaan perangkat.
- Backend tetap menentukan akses; hasil match fingerprint tidak otomatis berarti boleh masuk.
- Arsitektur fingerprint memakai adapter vendor supaya SDK dapat diganti.
- Pembayaran dianggap tunai dan hanya dicatat sebagai konfirmasi status oleh staf berwenang.
- SecuGen menjadi kandidat pertama untuk fingerprint spike, dengan Futronic dan HID sebagai pembanding.

## Deliverable

- Asumsi produk dan scope bisnis awal.
- Katalog paket dan aturan edge case awal.
- Role, scope, serta approval limit awal.
- Alur konfirmasi cash dan shortlist fingerprint.
- Threat model biometrik.
- Test plan perangkat dan POC.
- Android POC dengan mock scanner untuk menguji state machine tanpa hardware.

## Yang belum dapat dikunci tanpa input/perangkat

- Nama brand final.
- Harga paket nyata, pajak, serta kebijakan kontrak perusahaan.
- Scanner final setelah unit fisik dan SDK diuji.
- Threshold FAR/FRR setelah pengujian populasi nyata.
- Dasar hukum, wording consent, dan retention final setelah review legal/privacy.

## Exit criteria fase 0

- Dokumen discovery ditinjau pemilik bisnis.
- Minimal satu scanner dan SDK tersedia.
- POC melakukan capture, template extraction, enrollment, serta 1:N matching.
- Hasil uji latency/accuracy/reliability terdokumentasi.
- Threat model dan consent approach disetujui sebelum pilot member nyata.
