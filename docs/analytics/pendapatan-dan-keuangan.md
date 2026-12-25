# Analytics Konfirmasi Cash

## Metrik inti

- Jumlah dan nominal cash confirmation.
- Aktivasi yang dihasilkan dari cash confirmation.
- Membership masih `PENDING_CASH`.
- Cash reversal dan reason code.
- Nilai cash per active member bila nominal dicatat.
- Nilai cash per visit bila dibutuhkan sebagai indikator operasional.

## Dimensi

Receiving branch, home branch, usage branch, product, price version, receiving staff, campaign, sales owner, cohort, dan customer type.

## Attribution lintas cabang

Pisahkan:

- Acquisition branch: cabang yang menjual/memiliki member.
- Receiving branch: cabang/staf penerima cash.
- Consumption branch: cabang tempat benefit digunakan.

Jangan memaksa satu kolom branch menjawab semua pertanyaan.

## Rekonsiliasi dashboard

Dashboard harus dapat ditelusuri dari angka agregat ke cash confirmation dan reversal. Setiap refresh menampilkan data cutoff, currency, timezone, serta data-quality status.

## Forecast

Membership yang segera berakhir, pipeline aktivasi, expected cash manual, dan branch target. Forecast harus dipisahkan jelas dari actual.

## Kontrol

Ekspor rekap mengikuti periode operasional. Reversal setelah periode ditutup tetap muncul sebagai koreksi terpisah dan tidak menimpa histori.
