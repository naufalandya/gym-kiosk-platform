export type Branch = {
  id: string;
  code: string;
  name: string;
  city: string;
  timezone: string;
  status: "ACTIVE" | "TEMPORARILY_CLOSED";
  capacity: number;
};

export type Document = {
  code: string;
  version: number;
  title: string;
  category: string;
  body: string;
  required: boolean;
  checksum: string;
  active: boolean;
  publishedAt: string;
};

export type PublishDocumentInput = {
  code: string;
  title: string;
  category: string;
  body: string;
  required: boolean;
};

export type ConsentStatus = "CONSENTED" | "SUPERSEDED" | "OUTSTANDING";

export type MemberConsentStatus = {
  code: string;
  title: string;
  category: string;
  version: number;
  required: boolean;
  status: ConsentStatus;
  consentedVersion?: number;
  consentedAt?: string;
};

export type DataQualityIssue = {
  code: string;
  label: string;
  severity: "WARN" | "INFO";
  count: number;
  sampleMemberIds?: string[];
};

export type DataQualityReport = {
  generatedAt: string;
  scope: string;
  members: number;
  issues: DataQualityIssue[];
};

export type ClassStatus = "SCHEDULED" | "CANCELLED";

export type GymClass = {
  id: string;
  title: string;
  branchId: string;
  trainerId?: string;
  trainerName?: string;
  capacity: number;
  startsAt: string;
  endsAt: string;
  status: ClassStatus;
  notes?: string;
  createdBy: string;
  createdAt: string;
  bookedCount: number;
  waitlistCount: number;
};

export type BookingStatus = "BOOKED" | "WAITLISTED" | "CANCELLED" | "ATTENDED" | "NO_SHOW";

export type ClassBooking = {
  id: string;
  classId: string;
  memberId: string;
  memberName: string;
  status: BookingStatus;
  position: number;
  bookedAt: string;
  decidedBy: string;
};

export type PTPackage = {
  code: string;
  name: string;
  sessions: number;
  priceIdr: number;
  active: boolean;
};

export type PTSessionStatus = "SCHEDULED" | "COMPLETED" | "CANCELLED" | "NO_SHOW";

export type PTSession = {
  id: string;
  memberId: string;
  memberName: string;
  trainerId: string;
  trainerName: string;
  branchId: string;
  packageCode?: string;
  packageName?: string;
  startsAt: string;
  endsAt: string;
  status: PTSessionStatus;
  notes?: string;
  createdBy: string;
  createdAt: string;
};

export type Trainer = { id: string; name: string; branchScope: string[] };

export type Shift = {
  id: string;
  staffId: string;
  staffName: string;
  branchId: string;
  role: string;
  startsAt: string;
  endsAt: string;
  notes?: string;
  status: "SCHEDULED" | "CANCELLED";
  createdBy: string;
  createdAt: string;
};

export type AssignableStaff = {
  id: string;
  name: string;
  role: Role;
  branchScope: string[];
};

export type AnalyticsRevenuePoint = { month: string; amountIdr: number };
export type AnalyticsVisitPoint = { date: string; count: number };
export type BranchComparison = {
  branchId: string;
  branchName: string;
  activeMembers: number;
  visitsToday: number;
  revenueThisMonthIdr: number;
};

export type AnalyticsSummary = {
  scope: string;
  generatedAt: string;
  totalMembers: number;
  activeMembers: number;
  pendingCash: number;
  frozenMembers: number;
  expiringSoon: number;
  retentionRate: number;
  churnRate: number;
  atRisk: number;
  riskBreakdown: Record<string, number>;
  revenueThisMonthIdr: number;
  revenueLastMonthIdr: number;
  revenueTrend: AnalyticsRevenuePoint[];
  visitsToday: number;
  uniqueVisitorsToday: number;
  visitsTrend: AnalyticsVisitPoint[];
  branches: BranchComparison[] | null;
};

export type Plan = {
  code: string;
  name: string;
  durationDays: number;
  priceIdr: number;
  active: boolean;
};

export type CreatePlanInput = {
  code: string;
  name: string;
  durationDays: number;
  priceIdr: number;
};

export type CreateBranchInput = {
  code?: string;
  name: string;
  city: string;
  timezone?: string;
  status: "ACTIVE" | "TEMPORARILY_CLOSED";
  capacity: number;
};

export type UpdateBranchInput = {
  name?: string;
  city?: string;
  timezone?: string;
  status?: "ACTIVE" | "TEMPORARILY_CLOSED";
  capacity?: number;
};

export type UpdatePlanInput = {
  name?: string;
  durationDays?: number;
  priceIdr?: number;
  active?: boolean;
};

export type MembershipStatus =
  | "PENDING_CASH"
  | "SCHEDULED"
  | "ACTIVE"
  | "FROZEN"
  | "EXPIRED"
  | "CANCELLED";

export type Member = {
  id: string;
  memberNumber: string;
  fullName: string;
  preferredName: string;
  phone: string;
  email: string;
  homeBranchId: string;
  status: "REGISTERED" | "ACTIVE" | "INACTIVE" | "SUSPENDED";
  registeredAt: string;
  firstActivatedAt?: string;
  currentActiveSince?: string;
  lastVisitAt?: string;
  visits30Days: number;
  retentionRisk: "LOW" | "MEDIUM" | "HIGH" | "NEW";
  fingerprintState: "NOT_ENROLLED" | "ENROLLED" | "REVOKED";
  membership: {
    id: string;
    planCode: string;
    planName: string;
    status: MembershipStatus;
    startsOn: string;
    expiresOn: string;
    cashConfirmed: boolean;
    cashConfirmedAt?: string;
    frozenAt?: string;
    freezeEndsOn?: string;
    cancelledAt?: string;
    inGrace?: boolean;
  };
};

export type DashboardSummary = {
  activeMembers: number;
  pendingCash: number;
  visitsToday: number;
  atRiskMembers: number;
  cashConfirmedToday: number;
  occupancy: number;
  occupancyCapacity: number;
  retentionRate: number;
};

export type Visit = {
  id: string;
  memberId: string;
  memberName?: string;
  memberNumber?: string;
  branchId: string;
  deviceId: string;
  eventId: string;
  checkInAt: string;
  source: "FINGERPRINT" | string;
	status: "VALID" | "VOIDED";
	correctionReason?: string;
	correctedBy?: string;
	correctedAt?: string;
};

export type Device = {
	id: string;
	branchId: string;
	name: string;
	active: boolean;
	appVersion: number;
	minimumAppVersion: number;
	scannerStatus: string;
	lastSeenAt?: string;
	lastHeartbeatAt?: string;
	createdAt: string;
};

export type RegisterMemberInput = {
  fullName: string;
  preferredName: string;
  phone: string;
  email: string;
  homeBranchId: string;
  planCode: string;
  startsOn: string;
  expiresOn?: string;
};

export type Role = "SUPERADMIN" | "AREA_MANAGER" | "BRANCH_ADMIN" | "FRONT_DESK" | "TRAINER";

export type SessionUser = {
  id: string;
  name: string;
  email?: string;
  role: Role;
  branchScope: string[];
  mfaEnabled?: boolean;
};

export type Staff = {
  id: string;
  name: string;
  email: string;
  role: Role;
  branchScope: string[];
  mfaEnabled: boolean;
  active: boolean;
};

export type CreateStaffInput = {
  name: string;
  email: string;
  password: string;
  role: Role;
  branchScope: string[];
};

export type UpdateStaffInput = {
  name?: string;
  role?: Role;
  branchScope?: string[];
  active?: boolean;
};

export type MemberTimelineEvent = {
  id: string;
  type: string;
  label: string;
  detail?: string;
  actorId?: string;
  at: string;
};

export type CashConfirmation = {
  id: string;
  memberId: string;
  membershipId: string;
  branchId: string;
  actorId: string;
  amountIdr?: number;
  receiptNumber?: string;
  notes?: string;
  receivedAt: string;
  recordedAt: string;
  reversedAt?: string;
  reversedBy?: string;
  reversalReason?: string;
};

export type ApprovalStatus = "PENDING" | "APPROVED" | "REJECTED";

export type ApprovalRequest = {
  id: string;
  type: string;
  status: ApprovalStatus;
  subjectId: string;
  branchId: string;
  targetId: string;
  reason: string;
  requestedBy: string;
  requestedAt: string;
  decidedBy?: string;
  decidedAt?: string;
  decisionReason?: string;
  metadata?: Record<string, unknown>;
};

export type MemberProfile = {
  member: Member;
  homeBranch: Branch;
  cashConfirmations: CashConfirmation[];
  timeline: MemberTimelineEvent[];
};
