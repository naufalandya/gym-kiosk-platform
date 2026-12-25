import type { AnalyticsSummary, ApprovalRequest, AssignableStaff, BookingStatus, Branch, ClassBooking, ClassStatus, CreateBranchInput, CreatePlanInput, CreateStaffInput, UpdateBranchInput, DashboardSummary, DataQualityReport, Device, Document, GymClass, MemberConsentStatus, Member, MemberProfile, Plan, PTPackage, PTSession, PublishDocumentInput, RegisterMemberInput, SessionUser, Shift, Staff, Trainer, UpdatePlanInput, UpdateStaffInput, Visit } from "./types";

let csrfToken = "";

type ApiErrorShape = { error?: { code?: string; message?: string } };

async function request<T>(path: string, init?: RequestInit): Promise<T> {
	const method = init?.method ?? "GET";
  const response = await fetch(`/api/v1${path}`, {
    ...init,
		credentials: "include",
    headers: {
			"Content-Type": "application/json",
			...(method !== "GET" && csrfToken ? { "X-CSRF-Token": csrfToken } : {}),
			...init?.headers,
		},
  });
  if (!response.ok) {
    const payload = (await response.json().catch(() => ({}))) as ApiErrorShape;
    throw new Error(payload.error?.message ?? "Permintaan belum berhasil. Coba kembali.");
  }
  if (response.status === 204 || response.headers.get("Content-Length") === "0") {
    return undefined as T;
  }
  return response.json() as Promise<T>;
}

export const api = {
	session: async () => {
		const result = await request<{ user: SessionUser; csrfToken: string }>("/auth/session");
		csrfToken = result.csrfToken;
		return result.user;
	},
	login: async (email: string, password: string) => {
		const result = await request<{ user: SessionUser; csrfToken?: string; mfaRequired?: boolean; challengeId?: string }>("/auth/login", { method: "POST", body: JSON.stringify({ email, password }) });
		if (result.csrfToken) csrfToken = result.csrfToken;
		return result;
	},
	verifyMFA: async (challengeId: string, code: string) => {
		const result = await request<{ user: SessionUser; csrfToken: string }>("/auth/mfa/verify", { method: "POST", body: JSON.stringify({ challengeId, code }) });
		csrfToken = result.csrfToken;
		return result.user;
	},
	logout: async () => {
		await request<void>("/auth/logout", { method: "POST" });
		csrfToken = "";
	},
  branches: async () => (await request<{ items: Branch[] }>("/branches")).items,
  createBranch: (input: CreateBranchInput) =>
    request<Branch>("/branches", { method: "POST", body: JSON.stringify(input) }),
  updateBranch: (id: string, input: UpdateBranchInput) =>
    request<Branch>(`/branches/${id}`, { method: "PATCH", body: JSON.stringify(input) }),
  plans: async () => (await request<{ items: Plan[] }>("/plans")).items,
  createPlan: (input: CreatePlanInput) =>
    request<Plan>("/plans", { method: "POST", body: JSON.stringify(input) }),
  updatePlan: (code: string, input: UpdatePlanInput) =>
    request<Plan>(`/plans/${code}`, { method: "PATCH", body: JSON.stringify(input) }),
  documents: async () => (await request<{ items: Document[] }>("/documents")).items,
  publishDocument: (input: PublishDocumentInput) =>
    request<Document>("/documents", { method: "POST", body: JSON.stringify(input) }),
  setDocumentActive: (code: string, active: boolean) =>
    request<Document>(`/documents/${code}`, { method: "PATCH", body: JSON.stringify({ active }) }),
  memberConsents: async (memberId: string) => (await request<{ items: MemberConsentStatus[] }>(`/members/${memberId}/consents`)).items,
  recordConsent: (memberId: string, documentCode: string, method = "in_person_assisted") =>
    request<unknown>(`/members/${memberId}/consents`, { method: "POST", body: JSON.stringify({ documentCode, method }) }),
  dashboard: (branchId = "") =>
    request<DashboardSummary>(`/dashboard${branchId ? `?branch_id=${encodeURIComponent(branchId)}` : ""}`),
  analytics: (branchId = "") =>
    request<AnalyticsSummary>(`/analytics${branchId ? `?branch_id=${encodeURIComponent(branchId)}` : ""}`),
  dataQuality: (branchId = "") =>
    request<DataQualityReport>(`/data-quality${branchId ? `?branch_id=${encodeURIComponent(branchId)}` : ""}`),
  downloadExport: async (dataset: string, branchId = "") => {
    const params = new URLSearchParams({ dataset });
    if (branchId) params.set("branch_id", branchId);
    const response = await fetch(`/api/v1/exports?${params}`, { credentials: "include" });
    if (!response.ok) {
      const payload = (await response.json().catch(() => ({}))) as { error?: { message?: string } };
      throw new Error(payload.error?.message ?? "Export gagal.");
    }
    const blob = await response.blob();
    const url = URL.createObjectURL(blob);
    const link = document.createElement("a");
    link.href = url;
    link.download = `gymops-${dataset}.csv`;
    document.body.appendChild(link);
    link.click();
    link.remove();
    URL.revokeObjectURL(url);
  },
  visits: async (branchId = "", limit = 100, query = "") => {
    const params = new URLSearchParams({ limit: String(limit) });
    if (branchId) params.set("branch_id", branchId);
    if (query) params.set("query", query);
    return (await request<{ items: Visit[] }>(`/visits?${params}`)).items;
  },
	voidVisit: (visitId: string, reason: string) => request<Visit>(`/visits/${visitId}/void`, { method: "POST", body: JSON.stringify({ reason }) }),
	devices: async () => (await request<{ items: Device[] }>("/devices")).items,
	registerDevice: (branchId: string, name: string) => request<{ device: Device; token: string }>("/devices", { method: "POST", body: JSON.stringify({ branchId, name }) }),
	updateDevice: (deviceId: string, input: { active?: boolean; minimumAppVersion?: number }) => request<Device>(`/devices/${deviceId}`, { method: "PATCH", body: JSON.stringify(input) }),
	enrollBiometric: (memberId: string, subjectReference: string) => request<unknown>(`/members/${memberId}/biometric-subjects`, { method: "POST", body: JSON.stringify({ subjectReference }) }),
	issueAccessCode: (memberId: string, branchId: string) => request<{ accessCode: { expiresAt: string }; code: string }>(`/members/${memberId}/access-codes`, { method: "POST", body: JSON.stringify({ branchId }) }),
  members: async (branchId = "", query = "") => {
    const params = new URLSearchParams();
    if (branchId) params.set("branch_id", branchId);
    if (query) params.set("query", query);
    const suffix = params.size ? `?${params}` : "";
    return (await request<{ items: Member[] }>(`/members${suffix}`)).items;
  },
  searchMembers: async (query: string, branchId = "", limit = 8) => {
    const params = new URLSearchParams({ query, limit: String(limit) });
    if (branchId) params.set("branch_id", branchId);
    return (await request<{ items: Member[] }>(`/members/search?${params}`)).items;
  },
	memberProfile: (memberId: string) => request<MemberProfile>(`/members/${memberId}/profile`),
  registerMember: (input: RegisterMemberInput) =>
    request<Member>("/members", { method: "POST", body: JSON.stringify(input) }),
  confirmCash: (memberId: string, branchId: string, amountIdr: number, receiptNumber: string, notes: string) =>
    request<{ member: Member }>(`/members/${memberId}/cash-confirmations`, {
      method: "POST",
      headers: { "Idempotency-Key": crypto.randomUUID() },
      body: JSON.stringify({ branchId, amountIdr, receiptNumber, notes }),
    }),
  renewMembership: (memberId: string, body: { expiresOn: string; planCode?: string; planName?: string; receiptNumber?: string; reason: string }) =>
    request<{ member: Member }>(`/members/${memberId}/membership/renew`, { method: "POST", body: JSON.stringify(body) }),
  freezeMembership: (memberId: string, days: number, reason: string) =>
    request<{ member: Member }>(`/members/${memberId}/membership/freeze`, { method: "POST", body: JSON.stringify({ days, reason }) }),
  unfreezeMembership: (memberId: string, reason: string) =>
    request<{ member: Member }>(`/members/${memberId}/membership/unfreeze`, { method: "POST", body: JSON.stringify({ reason }) }),
  cancelMembership: (memberId: string, reason: string) =>
    request<{ member: Member }>(`/members/${memberId}/membership/cancel`, { method: "POST", body: JSON.stringify({ reason }) }),
  reactivateMembership: (memberId: string, body: { expiresOn: string; planCode?: string; planName?: string; reason: string }) =>
    request<{ member: Member }>(`/members/${memberId}/membership/reactivate`, { method: "POST", body: JSON.stringify(body) }),
  requestCashReversal: (memberId: string, confirmationId: string, reason: string) =>
    request<ApprovalRequest>(`/members/${memberId}/cash-reversals`, { method: "POST", body: JSON.stringify({ confirmationId, reason }) }),
  approvals: async (status = "") => (await request<{ items: ApprovalRequest[] }>(`/approvals${status ? `?status=${status}` : ""}`)).items,
  approveApproval: (id: string, reason: string) =>
    request<ApprovalRequest>(`/approvals/${id}/approve`, { method: "POST", body: JSON.stringify({ reason }) }),
  rejectApproval: (id: string, reason: string) =>
    request<ApprovalRequest>(`/approvals/${id}/reject`, { method: "POST", body: JSON.stringify({ reason }) }),
  shifts: async (branchId = "", from = "", to = "") => {
    const params = new URLSearchParams();
    if (branchId) params.set("branch_id", branchId);
    if (from) params.set("from", from);
    if (to) params.set("to", to);
    const suffix = params.size ? `?${params}` : "";
    return (await request<{ items: Shift[] }>(`/shifts${suffix}`)).items;
  },
  createShift: (body: { staffId: string; branchId: string; role: string; startsAt: string; endsAt: string; notes: string }) =>
    request<Shift>("/shifts", { method: "POST", body: JSON.stringify(body) }),
  updateShift: (id: string, body: { status?: "SCHEDULED" | "CANCELLED"; role?: string; startsAt?: string; endsAt?: string; notes?: string }) =>
    request<Shift>(`/shifts/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
  assignableStaff: async () => (await request<{ items: AssignableStaff[] }>("/staff/assignable")).items,
  classes: async (branchId = "", from = "", to = "") => {
    const params = new URLSearchParams();
    if (branchId) params.set("branch_id", branchId);
    if (from) params.set("from", from);
    if (to) params.set("to", to);
    const suffix = params.size ? `?${params}` : "";
    return (await request<{ items: GymClass[] }>(`/classes${suffix}`)).items;
  },
  createClass: (body: { title: string; branchId: string; trainerId: string; capacity: number; startsAt: string; endsAt: string; notes: string }) =>
    request<GymClass>("/classes", { method: "POST", body: JSON.stringify(body) }),
  updateClass: (id: string, body: { title?: string; capacity?: number; startsAt?: string; endsAt?: string; notes?: string; status?: ClassStatus }) =>
    request<GymClass>(`/classes/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
  classRoster: (id: string) => request<{ class: GymClass; bookings: ClassBooking[] }>(`/classes/${id}/bookings`),
  bookClass: (id: string, memberId: string) =>
    request<ClassBooking>(`/classes/${id}/bookings`, { method: "POST", body: JSON.stringify({ memberId }) }),
  updateClassBooking: (bookingId: string, status: BookingStatus) =>
    request<unknown>(`/class-bookings/${bookingId}`, { method: "PATCH", body: JSON.stringify({ status }) }),
  ptPackages: async () => (await request<{ items: PTPackage[] }>("/pt-packages")).items,
  createPTPackage: (body: { code: string; name: string; sessions: number; priceIdr: number }) =>
    request<PTPackage>("/pt-packages", { method: "POST", body: JSON.stringify(body) }),
  updatePTPackage: (code: string, body: { name?: string; sessions?: number; priceIdr?: number; active?: boolean }) =>
    request<PTPackage>(`/pt-packages/${code}`, { method: "PATCH", body: JSON.stringify(body) }),
  ptSessions: async (branchId = "", trainerId = "", from = "", to = "") => {
    const params = new URLSearchParams();
    if (branchId) params.set("branch_id", branchId);
    if (trainerId) params.set("trainer_id", trainerId);
    if (from) params.set("from", from);
    if (to) params.set("to", to);
    const suffix = params.size ? `?${params}` : "";
    return (await request<{ items: PTSession[] }>(`/pt-sessions${suffix}`)).items;
  },
  createPTSession: (body: { memberId: string; trainerId: string; branchId: string; packageCode: string; startsAt: string; endsAt: string; notes: string }) =>
    request<PTSession>("/pt-sessions", { method: "POST", body: JSON.stringify(body) }),
  updatePTSession: (id: string, body: { status?: PTSession["status"]; startsAt?: string; endsAt?: string; notes?: string }) =>
    request<PTSession>(`/pt-sessions/${id}`, { method: "PATCH", body: JSON.stringify(body) }),
  trainers: async () => (await request<{ items: Trainer[] }>("/trainers")).items,
  staff: async () => (await request<{ items: Staff[] }>("/staff")).items,
  createStaff: (input: CreateStaffInput) =>
    request<Staff>("/staff", { method: "POST", body: JSON.stringify(input) }),
  updateStaff: (id: string, input: UpdateStaffInput) =>
    request<Staff>(`/staff/${id}`, { method: "PATCH", body: JSON.stringify(input) }),
  resetStaffPassword: (id: string, password: string) =>
    request<void>(`/staff/${id}/password`, { method: "POST", body: JSON.stringify({ password }) }),
  enableStaffMFA: (id: string) =>
    request<{ secret: string; otpauthUrl: string }>(`/staff/${id}/mfa`, { method: "POST" }),
  disableStaffMFA: (id: string) => request<void>(`/staff/${id}/mfa`, { method: "DELETE" }),
};
