package gym

import "time"

type Role string

const (
	RoleSuperadmin  Role = "SUPERADMIN"
	RoleAreaManager Role = "AREA_MANAGER"
	RoleBranchAdmin Role = "BRANCH_ADMIN"
	RoleFrontDesk   Role = "FRONT_DESK"
	RoleTrainer     Role = "TRAINER"
)

type Actor struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	Role          Role     `json:"role"`
	BranchScope   []string `json:"branchScope"`
	Authenticated bool     `json:"-"`
}

type BranchStatus string

const (
	BranchActive            BranchStatus = "ACTIVE"
	BranchTemporarilyClosed BranchStatus = "TEMPORARILY_CLOSED"
)

type Branch struct {
	ID       string       `json:"id"`
	Code     string       `json:"code"`
	Name     string       `json:"name"`
	City     string       `json:"city"`
	Timezone string       `json:"timezone"`
	Status   BranchStatus `json:"status"`
	Capacity int          `json:"capacity"`
}

type MemberStatus string

const (
	MemberRegistered MemberStatus = "REGISTERED"
	MemberActive     MemberStatus = "ACTIVE"
	MemberInactive   MemberStatus = "INACTIVE"
	MemberSuspended  MemberStatus = "SUSPENDED"
)

type MembershipStatus string

const (
	MembershipPendingCash MembershipStatus = "PENDING_CASH"
	MembershipScheduled   MembershipStatus = "SCHEDULED"
	MembershipActive      MembershipStatus = "ACTIVE"
	MembershipFrozen      MembershipStatus = "FROZEN"
	MembershipExpired     MembershipStatus = "EXPIRED"
	MembershipCancelled   MembershipStatus = "CANCELLED"
)

// MembershipGracePeriod is the window after ExpiresOn during which an expired
// membership can still be renewed without a full reactivation.
const MembershipGracePeriod = 7 * 24 * time.Hour

// MaxFreezeDays caps a single freeze request.
const MaxFreezeDays = 180

type ClassStatus string

const (
	ClassScheduled ClassStatus = "SCHEDULED"
	ClassCancelled ClassStatus = "CANCELLED"
)

type GymClass struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	BranchID    string      `json:"branchId"`
	TrainerID   string      `json:"trainerId,omitempty"`
	TrainerName string      `json:"trainerName,omitempty"`
	Capacity    int         `json:"capacity"`
	StartsAt    time.Time   `json:"startsAt"`
	EndsAt      time.Time   `json:"endsAt"`
	Status      ClassStatus `json:"status"`
	Notes       string      `json:"notes,omitempty"`
	CreatedBy   string      `json:"createdBy"`
	CreatedAt   time.Time   `json:"createdAt"`
	// Computed at read time, not persisted.
	BookedCount   int `json:"bookedCount"`
	WaitlistCount int `json:"waitlistCount"`
}

type BookingStatus string

const (
	BookingBooked     BookingStatus = "BOOKED"
	BookingWaitlisted BookingStatus = "WAITLISTED"
	BookingCancelled  BookingStatus = "CANCELLED"
	BookingAttended   BookingStatus = "ATTENDED"
	BookingNoShow     BookingStatus = "NO_SHOW"
)

type ClassBooking struct {
	ID         string        `json:"id"`
	ClassID    string        `json:"classId"`
	MemberID   string        `json:"memberId"`
	MemberName string        `json:"memberName"`
	Status     BookingStatus `json:"status"`
	Position   int           `json:"position"`
	BookedAt   time.Time     `json:"bookedAt"`
	DecidedBy  string        `json:"decidedBy"`
}

type CreateClassInput struct {
	Title     string    `json:"title"`
	BranchID  string    `json:"branchId"`
	TrainerID string    `json:"trainerId"`
	Capacity  int       `json:"capacity"`
	StartsAt  time.Time `json:"startsAt"`
	EndsAt    time.Time `json:"endsAt"`
	Notes     string    `json:"notes"`
}

type UpdateClassInput struct {
	Title    *string      `json:"title,omitempty"`
	Capacity *int         `json:"capacity,omitempty"`
	StartsAt *time.Time   `json:"startsAt,omitempty"`
	EndsAt   *time.Time   `json:"endsAt,omitempty"`
	Notes    *string      `json:"notes,omitempty"`
	Status   *ClassStatus `json:"status,omitempty"`
}

type PTPackage struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Sessions int    `json:"sessions"`
	PriceIDR int64  `json:"priceIdr"`
	Active   bool   `json:"active"`
}

type CreatePTPackageInput struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	Sessions int    `json:"sessions"`
	PriceIDR int64  `json:"priceIdr"`
}

type UpdatePTPackageInput struct {
	Name     *string `json:"name,omitempty"`
	Sessions *int    `json:"sessions,omitempty"`
	PriceIDR *int64  `json:"priceIdr,omitempty"`
	Active   *bool   `json:"active,omitempty"`
}

type PTSessionStatus string

const (
	PTScheduled PTSessionStatus = "SCHEDULED"
	PTCompleted PTSessionStatus = "COMPLETED"
	PTCancelled PTSessionStatus = "CANCELLED"
	PTNoShow    PTSessionStatus = "NO_SHOW"
)

type PTSession struct {
	ID          string          `json:"id"`
	MemberID    string          `json:"memberId"`
	MemberName  string          `json:"memberName"`
	TrainerID   string          `json:"trainerId"`
	TrainerName string          `json:"trainerName"`
	BranchID    string          `json:"branchId"`
	PackageCode string          `json:"packageCode,omitempty"`
	PackageName string          `json:"packageName,omitempty"`
	StartsAt    time.Time       `json:"startsAt"`
	EndsAt      time.Time       `json:"endsAt"`
	Status      PTSessionStatus `json:"status"`
	Notes       string          `json:"notes,omitempty"`
	CreatedBy   string          `json:"createdBy"`
	CreatedAt   time.Time       `json:"createdAt"`
}

type CreatePTSessionInput struct {
	MemberID    string    `json:"memberId"`
	TrainerID   string    `json:"trainerId"`
	BranchID    string    `json:"branchId"`
	PackageCode string    `json:"packageCode"`
	StartsAt    time.Time `json:"startsAt"`
	EndsAt      time.Time `json:"endsAt"`
	Notes       string    `json:"notes"`
}

type UpdatePTSessionInput struct {
	StartsAt *time.Time       `json:"startsAt,omitempty"`
	EndsAt   *time.Time       `json:"endsAt,omitempty"`
	Status   *PTSessionStatus `json:"status,omitempty"`
	Notes    *string          `json:"notes,omitempty"`
}

type ShiftStatus string

const (
	ShiftScheduled ShiftStatus = "SCHEDULED"
	ShiftCancelled ShiftStatus = "CANCELLED"
)

type Shift struct {
	ID        string      `json:"id"`
	StaffID   string      `json:"staffId"`
	StaffName string      `json:"staffName"`
	BranchID  string      `json:"branchId"`
	Role      string      `json:"role"`
	StartsAt  time.Time   `json:"startsAt"`
	EndsAt    time.Time   `json:"endsAt"`
	Notes     string      `json:"notes,omitempty"`
	Status    ShiftStatus `json:"status"`
	CreatedBy string      `json:"createdBy"`
	CreatedAt time.Time   `json:"createdAt"`
}

type CreateShiftInput struct {
	StaffID  string    `json:"staffId"`
	BranchID string    `json:"branchId"`
	Role     string    `json:"role"`
	StartsAt time.Time `json:"startsAt"`
	EndsAt   time.Time `json:"endsAt"`
	Notes    string    `json:"notes"`
}

type UpdateShiftInput struct {
	Role     *string      `json:"role,omitempty"`
	StartsAt *time.Time   `json:"startsAt,omitempty"`
	EndsAt   *time.Time   `json:"endsAt,omitempty"`
	Notes    *string      `json:"notes,omitempty"`
	Status   *ShiftStatus `json:"status,omitempty"`
}

type Document struct {
	Code        string    `json:"code"`
	Version     int       `json:"version"`
	Title       string    `json:"title"`
	Category    string    `json:"category"`
	Body        string    `json:"body"`
	Required    bool      `json:"required"`
	Checksum    string    `json:"checksum"`
	Active      bool      `json:"active"`
	PublishedAt time.Time `json:"publishedAt"`
}

type PublishDocumentInput struct {
	Code     string `json:"code"`
	Title    string `json:"title"`
	Category string `json:"category"`
	Body     string `json:"body"`
	Required bool   `json:"required"`
}

type ConsentRecord struct {
	ID              string    `json:"id"`
	MemberID        string    `json:"memberId"`
	DocumentCode    string    `json:"documentCode"`
	DocumentVersion int       `json:"documentVersion"`
	DocumentTitle   string    `json:"documentTitle"`
	Method          string    `json:"method"`
	Checksum        string    `json:"checksum"`
	ActorID         string    `json:"actorId"`
	ConsentedAt     time.Time `json:"consentedAt"`
}

type RecordConsentInput struct {
	DocumentCode string `json:"documentCode"`
	Method       string `json:"method"`
}

type ConsentStatusValue string

const (
	ConsentConsented   ConsentStatusValue = "CONSENTED"
	ConsentSuperseded  ConsentStatusValue = "SUPERSEDED"
	ConsentOutstanding ConsentStatusValue = "OUTSTANDING"
)

type MemberConsentStatus struct {
	Code             string             `json:"code"`
	Title            string             `json:"title"`
	Category         string             `json:"category"`
	Version          int                `json:"version"`
	Required         bool               `json:"required"`
	Status           ConsentStatusValue `json:"status"`
	ConsentedVersion int                `json:"consentedVersion,omitempty"`
	ConsentedAt      *time.Time         `json:"consentedAt,omitempty"`
}

type Plan struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	DurationDays int    `json:"durationDays"`
	PriceIDR     int64  `json:"priceIdr"`
	Active       bool   `json:"active"`
}

type CreatePlanInput struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	DurationDays int    `json:"durationDays"`
	PriceIDR     int64  `json:"priceIdr"`
}

type UpdatePlanInput struct {
	Name         *string `json:"name,omitempty"`
	DurationDays *int    `json:"durationDays,omitempty"`
	PriceIDR     *int64  `json:"priceIdr,omitempty"`
	Active       *bool   `json:"active,omitempty"`
}

type Membership struct {
	ID              string           `json:"id"`
	PlanCode        string           `json:"planCode"`
	PlanName        string           `json:"planName"`
	Status          MembershipStatus `json:"status"`
	StartsOn        time.Time        `json:"startsOn"`
	ExpiresOn       time.Time        `json:"expiresOn"`
	CashConfirmed   bool             `json:"cashConfirmed"`
	CashConfirmedAt *time.Time       `json:"cashConfirmedAt,omitempty"`
	FrozenAt        *time.Time       `json:"frozenAt,omitempty"`
	FreezeEndsOn    *time.Time       `json:"freezeEndsOn,omitempty"`
	CancelledAt     *time.Time       `json:"cancelledAt,omitempty"`
	InGrace         bool             `json:"inGrace,omitempty"`
}

type Member struct {
	ID                 string       `json:"id"`
	MemberNumber       string       `json:"memberNumber"`
	FullName           string       `json:"fullName"`
	PreferredName      string       `json:"preferredName"`
	Phone              string       `json:"phone"`
	Email              string       `json:"email"`
	HomeBranchID       string       `json:"homeBranchId"`
	Status             MemberStatus `json:"status"`
	RegisteredAt       time.Time    `json:"registeredAt"`
	FirstActivatedAt   *time.Time   `json:"firstActivatedAt,omitempty"`
	CurrentActiveSince *time.Time   `json:"currentActiveSince,omitempty"`
	LastVisitAt        *time.Time   `json:"lastVisitAt,omitempty"`
	Visits30Days       int          `json:"visits30Days"`
	RetentionRisk      string       `json:"retentionRisk"`
	FingerprintState   string       `json:"fingerprintState"`
	Membership         Membership   `json:"membership"`
}

type CashConfirmation struct {
	ID             string     `json:"id"`
	IdempotencyKey string     `json:"idempotencyKey"`
	MemberID       string     `json:"memberId"`
	MembershipID   string     `json:"membershipId"`
	BranchID       string     `json:"branchId"`
	ActorID        string     `json:"actorId"`
	AmountIDR      int64      `json:"amountIdr,omitempty"`
	ReceiptNumber  string     `json:"receiptNumber,omitempty"`
	Notes          string     `json:"notes,omitempty"`
	ReceivedAt     time.Time  `json:"receivedAt"`
	RecordedAt     time.Time  `json:"recordedAt"`
	ReversedAt     *time.Time `json:"reversedAt,omitempty"`
	ReversedBy     string     `json:"reversedBy,omitempty"`
	ReversalReason string     `json:"reversalReason,omitempty"`
}

type ApprovalStatus string

const (
	ApprovalPending  ApprovalStatus = "PENDING"
	ApprovalApproved ApprovalStatus = "APPROVED"
	ApprovalRejected ApprovalStatus = "REJECTED"
)

// ApprovalTypeCashReversal is the only approval type implemented so far.
const ApprovalTypeCashReversal = "cash.reversal"

type ApprovalRequest struct {
	ID             string         `json:"id"`
	Type           string         `json:"type"`
	Status         ApprovalStatus `json:"status"`
	SubjectID      string         `json:"subjectId"`
	BranchID       string         `json:"branchId"`
	TargetID       string         `json:"targetId"`
	Reason         string         `json:"reason"`
	RequestedBy    string         `json:"requestedBy"`
	RequestedAt    time.Time      `json:"requestedAt"`
	DecidedBy      string         `json:"decidedBy,omitempty"`
	DecidedAt      *time.Time     `json:"decidedAt,omitempty"`
	DecisionReason string         `json:"decisionReason,omitempty"`
	Metadata       map[string]any `json:"metadata,omitempty"`
}

type AuditEvent struct {
	ID        string         `json:"id"`
	ActorID   string         `json:"actorId"`
	Action    string         `json:"action"`
	SubjectID string         `json:"subjectId"`
	BranchID  string         `json:"branchId"`
	Reason    string         `json:"reason,omitempty"`
	At        time.Time      `json:"at"`
	Metadata  map[string]any `json:"metadata,omitempty"`
}

type DashboardSummary struct {
	ActiveMembers      int     `json:"activeMembers"`
	PendingCash        int     `json:"pendingCash"`
	VisitsToday        int     `json:"visitsToday"`
	AtRiskMembers      int     `json:"atRiskMembers"`
	CashConfirmedToday int     `json:"cashConfirmedToday"`
	Occupancy          int     `json:"occupancy"`
	OccupancyCapacity  int     `json:"occupancyCapacity"`
	RetentionRate      float64 `json:"retentionRate"`
}

type RegisterMemberInput struct {
	FullName      string    `json:"fullName"`
	PreferredName string    `json:"preferredName"`
	Phone         string    `json:"phone"`
	Email         string    `json:"email"`
	HomeBranchID  string    `json:"homeBranchId"`
	PlanCode      string    `json:"planCode"`
	PlanName      string    `json:"planName"`
	StartsOn      time.Time `json:"startsOn"`
	ExpiresOn     time.Time `json:"expiresOn"`
}

type ConfirmCashInput struct {
	BranchID      string    `json:"branchId"`
	AmountIDR     int64     `json:"amountIdr,omitempty"`
	ReceiptNumber string    `json:"receiptNumber,omitempty"`
	Notes         string    `json:"notes,omitempty"`
	ReceivedAt    time.Time `json:"receivedAt"`
}

type RenewMembershipInput struct {
	ExpiresOn     time.Time `json:"expiresOn"`
	PlanCode      string    `json:"planCode,omitempty"`
	PlanName      string    `json:"planName,omitempty"`
	ReceiptNumber string    `json:"receiptNumber,omitempty"`
	Reason        string    `json:"reason"`
}

type FreezeMembershipInput struct {
	Days   int    `json:"days"`
	Reason string `json:"reason"`
}

type ReactivateMembershipInput struct {
	ExpiresOn time.Time `json:"expiresOn"`
	PlanCode  string    `json:"planCode,omitempty"`
	PlanName  string    `json:"planName,omitempty"`
	Reason    string    `json:"reason"`
}

type ReasonInput struct {
	Reason string `json:"reason"`
}

type RequestCashReversalInput struct {
	ConfirmationID string `json:"confirmationId"`
	Reason         string `json:"reason"`
}

type MemberTimelineEvent struct {
	ID      string    `json:"id"`
	Type    string    `json:"type"`
	Label   string    `json:"label"`
	Detail  string    `json:"detail,omitempty"`
	ActorID string    `json:"actorId,omitempty"`
	At      time.Time `json:"at"`
}

type MemberProfile struct {
	Member            Member                `json:"member"`
	HomeBranch        Branch                `json:"homeBranch"`
	CashConfirmations []CashConfirmation    `json:"cashConfirmations"`
	Timeline          []MemberTimelineEvent `json:"timeline"`
}

type Device struct {
	ID                string     `json:"id"`
	BranchID          string     `json:"branchId"`
	Name              string     `json:"name"`
	TokenHash         []byte     `json:"-"`
	Active            bool       `json:"active"`
	AppVersion        int        `json:"appVersion"`
	MinimumAppVersion int        `json:"minimumAppVersion"`
	ScannerStatus     string     `json:"scannerStatus"`
	LastSeenAt        *time.Time `json:"lastSeenAt,omitempty"`
	LastHeartbeatAt   *time.Time `json:"lastHeartbeatAt,omitempty"`
	CreatedAt         time.Time  `json:"createdAt"`
}

type BiometricSubject struct {
	Reference string     `json:"reference"`
	MemberID  string     `json:"memberId"`
	Active    bool       `json:"active"`
	CreatedAt time.Time  `json:"createdAt"`
	RevokedAt *time.Time `json:"revokedAt,omitempty"`
}

type AccessEvaluationInput struct {
	EventID          string    `json:"eventId"`
	DeviceID         string    `json:"deviceId"`
	BranchID         string    `json:"branchId"`
	SubjectReference string    `json:"subjectReference"`
	ScoreBand        string    `json:"scoreBand"`
	MatchScore       int       `json:"matchScore"`
	OccurredAt       time.Time `json:"occurredAt"`
	Offline          bool      `json:"offline"`
}

type AccessDecision struct {
	Granted         bool      `json:"granted"`
	DecisionCode    string    `json:"decisionCode"`
	SafeMessage     string    `json:"safeMessage"`
	SupportCode     string    `json:"supportCode,omitempty"`
	VisitID         string    `json:"visitId,omitempty"`
	DisplayName     string    `json:"displayName,omitempty"`
	MembershipLabel string    `json:"membershipLabel,omitempty"`
	ServerTime      time.Time `json:"serverTime"`
}

type AccessAttempt struct {
	EventID          string         `json:"eventId"`
	DeviceID         string         `json:"deviceId"`
	BranchID         string         `json:"branchId"`
	SubjectReference string         `json:"subjectReference"`
	MemberID         string         `json:"memberId,omitempty"`
	ScoreBand        string         `json:"scoreBand"`
	MatchScore       int            `json:"matchScore"`
	Offline          bool           `json:"offline"`
	OccurredAt       time.Time      `json:"occurredAt"`
	RecordedAt       time.Time      `json:"recordedAt"`
	Decision         AccessDecision `json:"decision"`
}

type Visit struct {
	ID               string     `json:"id"`
	MemberID         string     `json:"memberId"`
	MemberName       string     `json:"memberName,omitempty"`
	MemberNumber     string     `json:"memberNumber,omitempty"`
	BranchID         string     `json:"branchId"`
	DeviceID         string     `json:"deviceId"`
	EventID          string     `json:"eventId"`
	CheckInAt        time.Time  `json:"checkInAt"`
	Source           string     `json:"source"`
	Status           string     `json:"status"`
	CorrectionReason string     `json:"correctionReason,omitempty"`
	CorrectedBy      string     `json:"correctedBy,omitempty"`
	CorrectedAt      *time.Time `json:"correctedAt,omitempty"`
}

type AccessCode struct {
	ID        string     `json:"id"`
	MemberID  string     `json:"memberId"`
	BranchID  string     `json:"branchId"`
	CodeHash  []byte     `json:"-"`
	CreatedBy string     `json:"createdBy"`
	CreatedAt time.Time  `json:"createdAt"`
	ExpiresAt time.Time  `json:"expiresAt"`
	UsedAt    *time.Time `json:"usedAt,omitempty"`
}

type OfflineEntitlement struct {
	SubjectReference string    `json:"subjectReference"`
	MemberID         string    `json:"memberId"`
	DisplayName      string    `json:"displayName"`
	MembershipLabel  string    `json:"membershipLabel"`
	StartsOn         time.Time `json:"startsOn"`
	ExpiresOn        time.Time `json:"expiresOn"`
}
