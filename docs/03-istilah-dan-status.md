# Istilah dan Status

## Objek utama

- **Person**: identitas manusia; dapat menjadi prospek, member, staf, atau trainer.
- **Account**: kredensial login milik person.
- **Member Profile**: nomor member, bio, preferensi, dan relationship operasional.
- **Membership**: hak akses berdasarkan paket, periode, dan policy.
- **Cash Confirmation**: catatan bahwa pembayaran tunai telah diterima dan diverifikasi staf berwenang.
- **Visit**: kunjungan ke cabang, biasanya dibuka saat check-in dan ditutup saat check-out/timeout.
- **Home Branch**: cabang kepemilikan/akuisisi member.
- **Visited Branch**: cabang tempat aktivitas terjadi.
- **Entitlement**: hak spesifik seperti akses cabang, kelas, locker, atau sesi PT.

## Status akun

| Status | Arti |
|---|---|
| `INVITED` | Undangan dibuat, akun belum diselesaikan |
| `ACTIVE` | Dapat login |
| `LOCKED` | Dikunci karena keamanan atau kebijakan |
| `DISABLED` | Dinonaktifkan admin |
| `DECEASED` | Status administratif khusus, akses dihentikan |
| `ANONYMIZED` | Data pribadi telah dianonimkan sesuai kebijakan |

## Status member

| Status | Arti |
|---|---|
| `LEAD` | Masih prospek |
| `REGISTERED` | Profil member terbentuk tetapi belum punya membership aktif |
| `ACTIVE` | Memiliki minimal satu membership yang sedang berlaku dan valid |
| `INACTIVE` | Tidak ada membership aktif |
| `SUSPENDED` | Akses ditangguhkan karena policy/insiden |
| `BANNED` | Akses ditolak dengan keputusan berwenang |

## Status membership

| Status | Arti |
|---|---|
| `DRAFT` | Belum diajukan/dibayar |
| `PENDING_CASH` | Menunggu konfirmasi pembayaran cash |
| `SCHEDULED` | Sudah valid tetapi tanggal mulai belum tiba |
| `ACTIVE` | Sedang berlaku |
| `GRACE_PERIOD` | Masih diberi akses terbatas setelah membership seharusnya berakhir |
| `FROZEN` | Masa aktif dijeda sesuai aturan |
| `PAST_DUE` | Tagihan jatuh tempo belum lunas |
| `SUSPENDED` | Hak akses ditangguhkan |
| `EXPIRED` | Masa berlaku selesai |
| `CANCELLED` | Dibatalkan sesuai tanggal efektif |
| `REVOKED` | Dicabut karena koreksi/fraud/pelanggaran |

## Sumber tanggal penting

- `registered_at`: pertama menjadi profil member.
- `first_activated_at`: pertama kali membership aktif.
- `membership_started_at`: mulai membership tertentu.
- `current_active_since`: awal periode aktif saat ini, berubah setelah lapse/reactivation.
- `expires_at`: akhir hak akses saat ini.
- `cancel_requested_at`: permintaan berhenti.
- `cancel_effective_at`: tanggal berhenti efektif.
- `last_visit_at`: kunjungan valid terakhir.

## Prinsip status

Status member merupakan hasil dari membership dan policy, bukan toggle tanpa riwayat. Setiap transisi menyimpan status lama, status baru, waktu efektif, actor, sumber, alasan, dan correlation ID.
