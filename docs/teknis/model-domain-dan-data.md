# Model Domain dan Data

## Organization

- `Tenant(id, name, legal_entity, timezone, currency)`
- `Region(id, tenant_id, name)`
- `Branch(id, tenant_id, region_id, code, timezone, status, capacity)`
- `Facility`, `Zone`, `Device`, `BranchHours`, `HolidayException`

## Identity dan access

- `Person`, `Account`, `IdentityVerification`, `Session`
- `StaffEmployment`, `Role`, `Permission`, `RoleAssignment`, `DataScope`
- `ApprovalRequest`, `ApprovalDecision`

## Member

- `Member(id, tenant_id, person_id, member_number, home_branch_id, status)`
- `MemberContact`, `EmergencyContact`, `MemberPreference`, `MemberTag`
- `Consent`, `DocumentVersion`, `MemberDocument`
- `BiometricEnrollment` hanya berisi reference/template metadata sesuai arsitektur, bukan raw image.

## Membership

- `Product`, `ProductVersion`, `PriceBook`, `Price`
- `Membership`, `MembershipPeriod`, `Entitlement`, `MembershipAddOn`
- `MembershipStatusHistory`, `Freeze`, `Cancellation`, `Transfer`

## Cash confirmation

- `MembershipOrder`, `CashConfirmation`, `CashReversal`
- `CashShift`, `CashMovement` bila rekap kas diperlukan

## Attendance

- `AccessAttempt`: semua granted/denied/review.
- `Visit`: kunjungan valid.
- `AttendanceCorrection`: koreksi tanpa menghapus event asli.
- `DeviceEvent`: event mentah minimum dari kiosk.
- `OfflineEntitlementSnapshot`: data cache terikat device dan expiry.

## Classes dan PT

- `ClassDefinition`, `ClassSession`, `Room`, `Booking`, `WaitlistEntry`, `ClassAttendance`
- `TrainerProfile`, `TrainerAvailability`, `PTPackage`, `PTSession`, `WorkoutPlan`

## Operasi dan CRM

- `Lead`, `SalesActivity`, `Trial`, `Offer`, `Campaign`, `Voucher`, `ReferralReward`
- `Ticket`, `Incident`, `SLA`, `KnowledgeArticle`
- `Asset`, `MaintenancePlan`, `WorkOrder`, `InventoryItem`, `StockMovement`

## Prinsip model

- UUID/internal ID; business number unique per tenant.
- Timestamp UTC dan local date eksplisit untuk kontrak.
- Status history append-only untuk lifecycle penting.
- Money memiliki currency dan presisi tetap.
- Soft delete hanya untuk data yang tepat; ledger/audit menggunakan reversal.
- PII dan biometric reference dipisah serta terenkripsi.
- Foreign key tenant consistency divalidasi agar record tidak tertaut lintas tenant.
