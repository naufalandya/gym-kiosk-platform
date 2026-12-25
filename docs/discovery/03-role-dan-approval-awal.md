# Role dan Approval Awal

## Scope role

| Role | Scope default | Tujuan |
|---|---|---|
| Member | Self | Mengelola data dan layanan sendiri |
| Front Desk | Branch | Registrasi, enrollment, check-in, kasir |
| Trainer | Assigned | Kelas dan member yang ditugaskan |
| Sales | Branch/Group | Lead, trial, offer, conversion |
| Branch Admin | Branch | Operasional satu cabang |
| Area Manager | Branch Group | Operasional beberapa cabang |
| Finance | Tenant finansial | Rekap cash, reversal, dan audit |
| Support | Assigned/Tenant masked | Tiket dan bantuan |
| Superadmin | Tenant | Konfigurasi dan governance |

## Approval baseline

Angka berikut berupa persentase dari nilai transaksi atau batas nominal yang nanti dikonfigurasi. Belum merupakan kebijakan finansial final.

| Tindakan | Front Desk | Branch Admin | Area Manager | Finance | Superadmin |
|---|---:|---:|---:|---:|---:|
| Diskon | Maks. 5% | Maks. 15% | Maks. 30% | Review | Di atas 30% |
| Reversal cash | Tidak | Request | Approve limit | Process/review | Exception |
| Complimentary | Tidak | Request | Terbatas | Review | Approve |
| Backdate start | Tidak | Maks. 1 hari | Maks. 7 hari | Review | Exception |
| Extend expiry | Tidak | Maks. 3 hari | Maks. 14 hari | Review | Exception |
| Attendance correction | Reason | Approve cabang | Audit area | Tidak | Exception |
| Freeze exception | Request | Policy cabang | Approve | Dampak masa aktif | Exception |
| Ban/revoke | Tidak | Suspend sementara | Request/approve | Tidak | Final |

## Segregation of duties

- Requester cash reversal besar tidak boleh menjadi satu-satunya approver.
- Pembuat custom price tidak boleh publish sendirian.
- Enrollment operator tidak dapat mengubah consent member.
- Kiosk device credential tidak dapat memanggil endpoint admin.
- Finance tidak otomatis melihat data wellbeing/biometrik.
- Superadmin tidak otomatis dapat mengunduh template fingerprint.

## Review

Role assignment privileged memiliki expiry dan quarterly review. Staf keluar langsung kehilangan session, token, device access, dan assignment aktif tanpa menghapus histori.
