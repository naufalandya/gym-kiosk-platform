# Opsi Hardware Fingerprint & Arsitektur per Opsi

Panduan memilih perangkat sidik jari untuk check-in kehadiran GymOps, lengkap
dengan protokol tiap lapis dan gambaran arsitektur bila memakai opsi tersebut.

> **Wajib diprototipekan dulu.** SDK, lisensi, kapasitas template, kecepatan
> matching, dan dukungan versi Android tiap vendor berbeda. Protokol persis
> harus dikonfirmasi dari datasheet produk yang dibeli. Lihat juga
> [android-kiosk-fingerprint.md](android-kiosk-fingerprint.md).

## Dua lapis protokol

Selalu pisahkan dua lapis ini:

- **Lapis A — Sensor ↔ Host:** cara sidik jari sampai ke "otak" perangkat.
- **Lapis B — Host ↔ Backend GymOps:** cara hasilnya sampai ke server.

Prinsip kunci: **matching 1:N terjadi di device/SDK. Backend GymOps TIDAK
pernah menerima gambar atau template sidik jari** — hanya hasilnya
(`subjectReference` + skor). Backend GymOps hanya bicara **HTTPS + JSON REST**
dengan **Bearer token per-perangkat** (`Authorization: Bearer <deviceToken>`).

---

## Opsi 1 — Tablet Android + scanner khusus

Tablet dipajang di dinding/stand, dengan modul scanner sidik jari khusus
(bawaan terminal atau tertaut). Aplikasi `android-kiosk/` di repo ini menyasar
skenario ini.

**Lihat wujudnya (Google Images):**
- [android fingerprint attendance tablet kiosk](https://www.google.com/search?tbm=isch&q=android+fingerprint+attendance+tablet+kiosk)
- [biometric tablet fingerprint scanner stand](https://www.google.com/search?tbm=isch&q=biometric+tablet+fingerprint+scanner+stand)

**Protokol:**

| Lapis | Protokol |
|---|---|
| A. Sensor ↔ app | **SDK vendor** (native lib `.aar`/`.so` via JNI). Matching 1:N di dalam SDK. Bukan protokol jaringan. |
| B. App ↔ backend | **HTTPS + JSON REST**, `Authorization: Bearer <deviceToken>`, TLS (+ cert pinning opsional). |

**Arsitektur kalau pakai opsi ini:**

```
[Member tempel jari]
      │
      ▼
[Scanner] ──SDK vendor (in-app)──▶ [App Android Kiosk]
                                        │  HTTPS/JSON REST + Bearer deviceToken
                                        ▼
                              [Backend GymOps /api/v1/kiosk/access/evaluate]
                                        │  cek token, dedup eventId, threshold,
                                        │  membership/cabang/jam/kapasitas, catat Visit
                                        ▼
[Layar kiosk: "Halo Budi, aktif s/d 20 Okt"] ◀── AccessDecision
```

**Cocok bila:** butuh UI kaya (nama + status membership), enrollment di cabang,
fallback PIN/QR, mode offline, dan integrasi penuh ke GymOps. **Tanpa adapter.**

---

## Opsi 2 — Scanner USB + Android

HP/tablet Android biasa + scanner sidik jari yang dicolok lewat USB.

**Lihat wujudnya (Google Images):**
- [USB fingerprint scanner reader](https://www.google.com/search?tbm=isch&q=USB+fingerprint+scanner+reader)
- [USB fingerprint reader android otg](https://www.google.com/search?tbm=isch&q=usb+fingerprint+reader+android+otg)

**Protokol:**

| Lapis | Protokol |
|---|---|
| A. Sensor ↔ app | **USB** via **Android USB Host API** (`UsbManager`), biasanya dibungkus SDK vendor. Modul murah kadang **UART/serial (TTL)** atau **SPI** (mis. R307, GT-521Fxx) dengan protokol paket vendor. |
| B. App ↔ backend | Sama seperti Opsi 1: **HTTPS + JSON REST + Bearer**. |

**Arsitektur kalau pakai opsi ini:**

```
[Member tempel jari]
      │
      ▼
[Scanner USB] ──USB Host / UART (SDK)──▶ [App Android]
                                              │  HTTPS/JSON REST + Bearer
                                              ▼
                                    [Backend GymOps /api/v1/kiosk/...]
                                              │
                                              ▼
                        [Layar: hasil + alasan] ◀── AccessDecision
```

**Cocok bila:** mau lebih murah/fleksibel dan sudah punya HP/tablet, asalkan SDK
scanner mendukung Android USB Host. Fungsional sama dengan Opsi 1.

---

## Opsi 3 — Terminal biometrik mandiri ("kotak di pintu")

Kotak all-in-one di dinding: sensor + chip matching + relay pintu jadi satu
(ZKTeco, Hikvision, Suprema, dsb.). Inilah "kotak kecil / talenan mini di pintu".

**Lihat wujudnya (Google Images):**
- [fingerprint access control terminal door](https://www.google.com/search?tbm=isch&q=fingerprint+access+control+terminal+door)
- [ZKTeco fingerprint access control](https://www.google.com/search?tbm=isch&q=zkteco+fingerprint+access+control)
- [Hikvision fingerprint terminal](https://www.google.com/search?tbm=isch&q=hikvision+fingerprint+terminal)
- [wall mounted biometric door reader](https://www.google.com/search?tbm=isch&q=wall+mounted+biometric+door+reader)

**Protokol (2 sub-lapis):**

Terminal ↔ backend/server (jaringan):

| Vendor / gaya | Protokol |
|---|---|
| **ZKTeco** | **Push/ADMS** (device push via HTTP(S), format text "iclock") atau **PULL SDK** (TCP/UDP port **4370**) |
| **Hikvision** | **ISAPI** (HTTP/HTTPS RESTful, XML/JSON) + event push, atau **ISUP/EHome** (TCP) |
| **Suprema (BioStar 2)** | **BioStar 2 API** (HTTPS REST); device↔server TCP; terbaru **G-SDK (gRPC)** |
| Generik | **Webhook HTTP(S)** (device kirim event JSON/XML ke URL kita) |

Reader ↔ controller pintu (kabel fisik):

| Protokol | Sifat |
|---|---|
| **Wiegand** (26/34-bit) | 1 arah, klasik, **tanpa enkripsi** |
| **OSDP** (RS-485, SIA) | 2 arah, **ada Secure Channel (enkripsi)** — pengganti Wiegand yang direkomendasikan |
| **RS-232/RS-485 / TCP-IP** | serial atau Ethernet/Wi-Fi |

**Arsitektur kalau pakai opsi ini:**

```
[Member tempel jari]
      │
      ▼
[Terminal mandiri: capture + match 1:N on-device]
      │  protokol vendor (ZKTeco Push/HTTP · Hikvision ISAPI ·
      │  TCP 4370 · atau webhook)
      ▼
[Adapter / Middleware]  ──HTTPS/JSON REST + Bearer──▶  [Backend GymOps]
      ▲                                                      │
      └──────────────── hasil/keputusan ────────────────────┘
      │
      ▼
[Relay pintu] ──Wiegand / OSDP──▶ [Door controller → gembok pintu]
```

**Adapter itu apa:** layanan kecil yang menerjemahkan protokol vendor terminal
menjadi REST GymOps (dan menambah `Bearer` token). Diperlukan bila protokol
terminal biner/khusus (mis. ZKTeco 4370, ISUP). Bila terminal mendukung
**webhook HTTP generik**, ia bisa langsung menembak endpoint GymOps tanpa
adapter — asalkan format & auth cocok.

**Cocok bila:** kebutuhan utamanya kontrol pintu sederhana, plug-and-play, tanpa
membangun app. Kekurangannya: UI/feedback ke member terbatas, enrollment &
fallback lebih ribet.

---

## Standar format (interoperabilitas antar vendor)

Kalau ingin menukar template/gambar antar vendor atau menghindari lock-in:

- **ISO/IEC 19794-2** & **ANSI/INCITS 378** — format **template** minutiae.
- **WSQ** — kompresi **gambar** sidik jari (500 dpi, standar FBI).
- **CBEFF (ISO/IEC 19785)** & **BioAPI** — pembungkus/interface biometrik.
- Ganti algoritma/vendor dengan template tak kompatibel → **wajib re-enrollment**.

## Tabel keputusan singkat

| Kebutuhan | Rekomendasi |
|---|---|
| Check-in mandiri + status membership + enrollment + offline | **Opsi 1** (tablet + scanner) |
| Sama seperti Opsi 1 tapi lebih hemat, sudah punya tablet | **Opsi 2** (USB + Android) |
| Cukup buka pintu, tak mau bangun app | **Opsi 3** (terminal mandiri) + webhook/adapter |
| Pintu + pencatatan/policy terpusat | **Hybrid**: Opsi 3 buka pintu, GymOps catat via adapter |

## Endpoint kiosk GymOps (lapis B, semua opsi)

| Endpoint | Fungsi |
|---|---|
| `POST /api/v1/kiosk/access/evaluate` | Keputusan check-in online |
| `POST /api/v1/kiosk/access/fallback` | Jalur kode PIN/QR |
| `POST /api/v1/kiosk/access/sync` | Kirim antrean event offline (dedup by `eventId`) |
| `GET /api/v1/kiosk/entitlements` | Unduh cache entitlement untuk mode offline |
| `POST /api/v1/kiosk/heartbeat` | Health, versi app, sinyal tamper |

Integritas di semua opsi: `eventId` sebagai idempotency key (anti visit dobel),
anti-passback 5 menit, threshold match 80, device revoke → token invalid.
