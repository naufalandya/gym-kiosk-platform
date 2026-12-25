# Matriks Hak Akses

Hak akses menggunakan RBAC ditambah scope data. Role menjawab “boleh melakukan apa”, sedangkan scope menjawab “terhadap cabang/data mana”.

## Scope

- `SELF`: data milik pengguna sendiri.
- `ASSIGNED`: member/kelas/tiket yang ditugaskan.
- `BRANCH`: satu cabang.
- `BRANCH_GROUP`: beberapa cabang dalam area/region.
- `TENANT`: seluruh brand/perusahaan.
- `PLATFORM`: lintas tenant; hanya operator platform bila sistem SaaS.

## Matriks ringkas

| Kapabilitas | Member | Front Desk | Trainer | Admin Cabang | Admin Multi | Finance | Superadmin |
|---|---:|---:|---:|---:|---:|---:|---:|
| Lihat profil member | Self | Cabang/lookup | Assigned | Cabang | Scope | Masked | Tenant |
| Ubah bio dasar | Self | Terbatas | Tidak | Terbatas | Terbatas | Tidak | Ya |
| Aktivasi membership | Tidak | Sesuai policy | Tidak | Ya | Ya | Setelah paid | Ya |
| Override check-in | Tidak | Terbatas | Kelas sendiri | Ya | Ya | Tidak | Ya |
| Buat paket | Tidak | Tidak | Tidak | Draft lokal | Scope | Harga/pajak | Ya |
| Beri diskon | Tidak | Limit kecil | Tidak | Limit cabang | Limit area | Review | Tanpa limit policy |
| Refund | Request | Tidak/limit | Tidak | Request/limit | Approve limit | Process | Ya |
| Kelola staf | Tidak | Tidak | Tidak | Cabang | Scope | Tidak | Tenant |
| Lihat revenue | Sendiri | Transaksi shift | Tidak | Cabang | Scope | Tenant | Tenant |
| Lihat catatan kesehatan | Self | Darurat/minimum | Assigned + consent | Agregat | Agregat | Tidak | Default tidak |
| Ekspor data | Self | Tidak | Tidak | Limit | Scope | Finansial | Ya |
| Ubah role/permission | Tidak | Tidak | Tidak | Role lokal terbatas | Scope terbatas | Tidak | Ya |
| Lihat audit log | Aktivitas sendiri | Tindakan sendiri | Tindakan sendiri | Cabang | Scope | Finansial | Tenant |

## Aksi yang wajib memiliki alasan

- Check-in manual atau bypass blokir.
- Backdate tanggal mulai membership.
- Perubahan tanggal berakhir.
- Complimentary membership atau diskon di atas limit.
- Refund, void, reversal, dan write-off.
- Koreksi attendance.
- Membuka data sensitif melalui break-glass access.
- Merge akun duplikat.
- Transfer home branch.

## Approval berjenjang

Nilai batas approval harus dapat dikonfigurasi per tenant. Contoh: front desk boleh diskon maksimal 5%, admin cabang 15%, area manager 30%, dan lebih dari itu wajib superadmin. Pembuat request tidak boleh menjadi approver tunggal untuk transaksi berisiko tinggi.

## Kontrol teknis

- Permission diperiksa di backend, bukan hanya menyembunyikan tombol.
- Semua query otomatis difilter berdasarkan tenant dan branch scope.
- Ekspor menggunakan signed URL berumur pendek dan watermark actor.
- Perubahan role memutus session lama atau mewajibkan refresh token.
- Akses darurat memiliki expiry, alasan, dan notifikasi ke pihak pengawas.

