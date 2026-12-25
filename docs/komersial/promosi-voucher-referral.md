# Promosi, Voucher, dan Referral

## Jenis promosi

- Persentase atau nominal diskon.
- Waive enrollment fee.
- Free trial atau bonus periode.
- Bundling membership + PT/add-on.
- Corporate/partner pricing.
- Referral reward untuk referrer dan referee.
- Campaign khusus cabang, channel, atau periode.

## Rule engine

Setiap promo memiliki eligibility, applicable product/branch/channel, start/end, usage limit global/per person, minimum purchase, stackability, priority, dan budget/cap.

## Voucher

- Kode unik atau reusable campaign code.
- Status generated, distributed, redeemed, expired, revoked.
- Jangan menyimpan kode sensitif dalam log lengkap.
- Redemption idempotent dan terikat order.
- Reversal mengikuti policy bila order dibatalkan.

## Referral

- Kode/link referrer dan attribution window.
- Anti-self-referral dan deteksi akun/payment/device yang sama.
- Reward hanya setelah qualifying event, misalnya cash dikonfirmasi dan reversal window selesai.
- Reward menjadi ledger agar reversal dapat dilacak.

## Guardrail

- Preview perhitungan sebelum publish.
- Simulasi kombinasi promo dan pajak.
- Approval untuk diskon tinggi atau campaign budget besar.
- Stop switch bila terjadi abuse.
- Semua perubahan rule versioned; order lama memakai snapshot.

## Analytics

Redemption, conversion uplift, CAC setelah diskon, revenue net, repeat purchase, fraud rate, referral conversion, dan payback period.
