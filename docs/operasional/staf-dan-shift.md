# Staf dan Shift

## Profil staf

Person/account dipisahkan dari employment record. Simpan employee ID, role, home branch, assigned branches, manager, join/end date, status, qualification, dan emergency contact sesuai kebutuhan HR minimum.

## Status

`INVITED`, `ACTIVE`, `ON_LEAVE`, `SUSPENDED`, `TERMINATED`. Menonaktifkan employment harus mencabut session dan akses perangkat, tetapi tidak menghapus tindakan historis.

## Shift

- Template dan roster harian/mingguan.
- Assignment per cabang, area, dan fungsi.
- Clock-in/out opsional dan terpisah dari attendance member.
- Break, overtime flag, substitution, open shift, dan approval.
- Conflict detection antar-cabang.

## Role assignment

Role dapat sementara dengan start/end time. Contoh: staf cabang A membantu cabang B satu minggu tanpa memperoleh akses permanen. Privilege tinggi memerlukan approval dan expiry.

## Joiner, mover, leaver

- Joiner: invite, verifikasi, role, scope, training, MFA, activation.
- Mover: ubah branch/role dengan tanggal efektif dan review konflik akses.
- Leaver: cabut akses, revoke device/session/token, transfer pekerjaan, simpan histori.

## Monitoring

Laporan shift coverage, late/no-show staff bila dipakai, login berisiko, perubahan permission, override rate, transaksi kasir, dan training/certification expiry.

