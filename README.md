# GymOps — Multi-Branch Gym Operations & Biometric Kiosk Platform

Full-stack operational platform for multi-branch fitness facilities, combining a **Go REST API**, a **React/TypeScript multi-role web console**, and an **Android Kotlin fingerprint attendance kiosk POC**.

## Architecture

```text
┌──────────────────────────┐      ┌────────────────────────────────────────┐
│  Web Admin & Member UI   │─────►│          Go REST API (server/)         │
│  React + Vite + TS       │      │  Auth · RBAC · Memberships · Finance   │
└──────────────────────────┘      │  Consent Versioning · Access Control   │
                                  └───────────────────┬────────────────────┘
┌──────────────────────────┐                          │
│ Android Attendance Kiosk │──────────────────────────┘
│ Kotlin POC (Mock Sensor) │      PostgreSQL (production) / In-Memory (local dev)
└──────────────────────────┘
```

### Implemented Modules

- **Multi-Role Access Control:** Member, Front Desk Staff, Branch Admin, Multi-Branch Admin, and Superadmin scopes.
- **Membership Lifecycle:** Plan catalog, activation, freeze/resume, expiry tracking, and branch entitlements.
- **Financial Controls:** Payment recording with cash reversal workflows and supervisor approval trails.
- **Compliance & Consent Versioning:** Versioned member waivers/consent records tied to enrollment audits.
- **Biometric Attendance Kiosk POC:** Android Kotlin kiosk app (`android-kiosk/`) querying backend access authorization endpoints (uses a mock fingerprint scanner interface; hardware SDK integration is isolated behind the scanner boundary).

## Repository Layout

```text
.
├── server/          # Go REST API (auth, memberships, cash reversals, access decisions, unit & HTTP tests)
├── web/             # React + Vite + TypeScript admin and member portal
├── android-kiosk/   # Android Kotlin attendance kiosk proof-of-concept
├── docs/            # Architecture, discovery notes, and phase delivery reports
└── Makefile         # Build, test, and local run helpers
```

## Quickstart

### 1. Backend API (Go)

```bash
cd server
go run ./cmd/api
```

- Runs at `http://localhost:8080`.
- Without `GYMOPS_DATABASE_URL`, runs with a seeded in-memory store for instant local testing. Set `GYMOPS_DATABASE_URL` to connect to PostgreSQL.
- Local demo credentials: `admin@gymops.local` / `GymOpsDemo!2026` (development seed only; see [`server/README.md`](server/README.md)).

### 2. Web Portal (React + Vite)

```bash
cd web
pnpm install
pnpm dev
```

- Runs at `http://localhost:5173` and proxies `/api` requests to the Go backend.

### 3. Verification & Tests

```bash
# Backend unit tests & static analysis
cd server && go test ./... && go vet ./...

# Frontend tests & production build
cd web && pnpm test && pnpm build

# Android kiosk unit tests, lint & debug APK
cd android-kiosk && ./gradlew test lintDebug assembleDebug
```
