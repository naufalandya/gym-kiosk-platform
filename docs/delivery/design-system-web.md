# Design System Web GymOps

## Arah visual

GymOps adalah ruang kendali operasional: tenang, padat informasi, dan mudah dipindai. Warna hijau gelap memberi fondasi tepercaya; lime dipakai sebagai aksen tindakan dan status positif, bukan dekorasi berlebihan.

## Token inti

| Token | Nilai awal | Pemakaian |
|---|---|---|
| Shell | `#0B1F1A` | Sidebar dan identitas |
| Accent | `#C8F15A` | Primary action dan active navigation |
| Ink | `#17211D` | Teks utama |
| Muted | `#68746E` | Teks pendukung |
| Surface | `#FFFFFF` | Panel dan dialog |
| Canvas | `#F4F6F3` | Latar workspace |
| Border | `#DFE4DF` | Pemisah dan input |
| Radius | `16px` panel, `9–12px` control | Hirarki bentuk |

## Semantik status

- Hijau: aktif, berhasil, sehat.
- Kuning/amber: menunggu cash atau perlu tindakan.
- Merah: risiko tinggi, error, suspend, atau destructive.
- Biru: terjadwal atau informasi.
- Abu-abu: berakhir, nonaktif, atau belum tersedia.

Status selalu memakai label teks; warna bukan satu-satunya pembeda.

## Tipografi dan density

- Heading memakai font display dengan bobot 700–800.
- Body minimum 14–16px pada konten panjang; label operasional ringkas minimum 11–12px.
- Angka KPI memakai tabular alignment bila dibandingkan dalam tabel.
- Tabel desktop padat, tetapi action tetap memiliki target minimum sekitar 40px.

## Breakpoint

| Lebar | Perilaku |
|---|---|
| `> 1100px` | Empat KPI, dua kolom panel, sidebar tetap |
| `761–1100px` | Dua KPI per baris, panel satu kolom |
| `≤ 760px` | Sidebar drawer, toolbar bertumpuk, tabel dapat digeser |
| `≤ 430px` | KPI satu kolom |

## Pola interaksi

- Loading, empty, success, dan error state wajib tersedia.
- Mutasi cash memakai dialog konfirmasi eksplisit.
- Form mempertahankan label nyata; placeholder bukan pengganti label.
- Fokus keyboard terlihat jelas.
- Animasi dihentikan ketika `prefers-reduced-motion` aktif.
- Navigation item yang belum dibuat ditandai nonaktif, tidak menjadi dead link.

## Komponen foundation

- App shell, sidebar, top bar, branch selector.
- KPI card dan operational panel.
- Member avatar, status badge, fingerprint state.
- Search toolbar dan responsive data table.
- Primary/secondary/icon buttons.
- Registration dialog, cash confirmation dialog, toast.
