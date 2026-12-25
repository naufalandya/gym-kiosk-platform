# Notifikasi dan Komunikasi

## Kanal

Email, SMS, WhatsApp/provider messaging, web notification, dan pesan operasional pada kiosk. Kanal diaktifkan sesuai integrasi, consent, biaya, dan criticality.

## Jenis pesan

- OTP dan security alert.
- Registrasi, aktivasi, serta fingerprint enrollment reminder.
- Invoice, payment success/failure, retry, dan receipt.
- Expiry/renewal, freeze, cancel, dan reactivation.
- Booking confirmation, waitlist, class change, dan reminder.
- PT session reminder.
- Branch closure, safety, dan service incident.
- Marketing campaign dan retention outreach.

## Preference dan consent

Transactional/required service message dipisahkan dari marketing. Simpan preference per purpose dan channel. Unsubscribe marketing harus mudah, segera, dan tidak mematikan alert keamanan.

## Template

Template versioned per bahasa/brand/channel. Variable memakai allowlist dan preview sample. Perubahan kritis memerlukan review. Link menggunakan domain tepercaya serta expiry untuk tindakan sensitif.

## Delivery

Notification record menyimpan event source, recipient reference, template version, channel, provider ID, status, attempt, sent/delivered/failed time, dan error code. Retry tidak menggandakan pesan yang sudah accepted provider.

## Guardrail

Quiet hours, frequency cap, deduplication window, suppression list, masked log, dan fallback channel. Pesan kiosk tidak mengungkap alasan finansial/suspension sensitif di ruang publik.

## Analytics

Delivery rate, bounce/failure, opt-out, open/click bila tersedia, conversion, complaint, notification fatigue, dan incremental impact untuk campaign.

