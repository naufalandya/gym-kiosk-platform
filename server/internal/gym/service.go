package gym

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

type Service struct {
	store Store
	now   func() time.Time
}

func NewService(store Store, now func() time.Time) *Service {
	return &Service{store: store, now: now}
}

func (s *Service) ListBranches(ctx context.Context, actor Actor) ([]Branch, error) {
	if !actor.Authenticated {
		return nil, ErrUnauthenticated
	}
	branches, err := s.store.ListBranches(ctx)
	if err != nil {
		return nil, err
	}
	if actor.Role == RoleSuperadmin {
		return branches, nil
	}
	filtered := make([]Branch, 0, len(branches))
	for _, branch := range branches {
		if canAccessBranch(actor, branch.ID) {
			filtered = append(filtered, branch)
		}
	}
	return filtered, nil
}

// CreateBranchInput carries the fields needed to provision a new branch.
type CreateBranchInput struct {
	Code     string       `json:"code"`
	Name     string       `json:"name"`
	City     string       `json:"city"`
	Timezone string       `json:"timezone"`
	Status   BranchStatus `json:"status"`
	Capacity int          `json:"capacity"`
}

// CreateBranch provisions a new branch. Only a superadmin may do so. The code is
// derived from the name when omitted, and must be unique across branches.
func (s *Service) CreateBranch(ctx context.Context, actor Actor, input CreateBranchInput) (Branch, error) {
	if !actor.Authenticated {
		return Branch{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin {
		return Branch{}, ErrForbidden
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || input.Capacity < 0 {
		return Branch{}, ErrInvalidInput
	}
	status := input.Status
	if status == "" {
		status = BranchActive
	}
	if status != BranchActive && status != BranchTemporarilyClosed {
		return Branch{}, ErrInvalidInput
	}
	timezone := strings.TrimSpace(input.Timezone)
	if timezone == "" {
		timezone = "Asia/Jakarta"
	}

	existing, err := s.store.ListBranches(ctx)
	if err != nil {
		return Branch{}, err
	}
	taken := make(map[string]bool, len(existing))
	for _, b := range existing {
		taken[strings.ToUpper(b.Code)] = true
	}
	code := strings.ToUpper(strings.TrimSpace(input.Code))
	if code != "" {
		if taken[code] {
			return Branch{}, ErrConflict
		}
	} else {
		base := branchCodeFromName(name)
		code = base
		for i := 2; taken[code]; i++ {
			code = fmt.Sprintf("%s%d", base, i)
		}
	}

	branch := Branch{
		ID:       newID("branch"),
		Code:     code,
		Name:     name,
		City:     strings.TrimSpace(input.City),
		Timezone: timezone,
		Status:   status,
		Capacity: input.Capacity,
	}
	if err := s.store.SaveBranch(ctx, branch); err != nil {
		return Branch{}, err
	}
	return branch, nil
}

// UpdateBranchInput carries optional fields to change on an existing branch.
// The code is immutable to keep references stable.
type UpdateBranchInput struct {
	Name     *string       `json:"name,omitempty"`
	City     *string       `json:"city,omitempty"`
	Timezone *string       `json:"timezone,omitempty"`
	Status   *BranchStatus `json:"status,omitempty"`
	Capacity *int          `json:"capacity,omitempty"`
}

// UpdateBranch edits an existing branch. Only a superadmin may do so.
func (s *Service) UpdateBranch(ctx context.Context, actor Actor, id string, input UpdateBranchInput) (Branch, error) {
	if !actor.Authenticated {
		return Branch{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin {
		return Branch{}, ErrForbidden
	}
	branch, err := s.store.GetBranch(ctx, id)
	if err != nil {
		return Branch{}, err
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return Branch{}, ErrInvalidInput
		}
		branch.Name = name
	}
	if input.City != nil {
		branch.City = strings.TrimSpace(*input.City)
	}
	if input.Timezone != nil {
		if tz := strings.TrimSpace(*input.Timezone); tz != "" {
			branch.Timezone = tz
		}
	}
	if input.Status != nil {
		if *input.Status != BranchActive && *input.Status != BranchTemporarilyClosed {
			return Branch{}, ErrInvalidInput
		}
		branch.Status = *input.Status
	}
	if input.Capacity != nil {
		if *input.Capacity < 0 {
			return Branch{}, ErrInvalidInput
		}
		branch.Capacity = *input.Capacity
	}
	if err := s.store.SaveBranch(ctx, branch); err != nil {
		return Branch{}, err
	}
	return branch, nil
}

// branchCodeFromName builds a short uppercase alphanumeric code from a name.
func branchCodeFromName(name string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(name) {
		if (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	code := b.String()
	if len(code) > 10 {
		code = code[:10]
	}
	if code == "" {
		code = "BRANCH"
	}
	return code
}

func (s *Service) ListMembers(
	ctx context.Context,
	actor Actor,
	branchID string,
	query string,
) ([]Member, error) {
	if !actor.Authenticated {
		return nil, ErrUnauthenticated
	}
	if branchID != "" && !canAccessBranch(actor, branchID) {
		return nil, ErrForbidden
	}
	members, err := s.store.ListMembers(ctx)
	if err != nil {
		return nil, err
	}
	query = strings.ToLower(strings.TrimSpace(query))
	filtered := make([]Member, 0, len(members))
	for _, member := range members {
		if !canAccessBranch(actor, member.HomeBranchID) {
			continue
		}
		if branchID != "" && member.HomeBranchID != branchID {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(
			member.FullName+" "+member.MemberNumber+" "+member.Phone,
		), query) {
			continue
		}
		filtered = append(filtered, maskMemberForRole(decorateMember(member, s.now().UTC()), actor.Role))
	}
	return filtered, nil
}

// SearchMembers is the bounded lookup used by member pickers throughout the
// admin UI. It keeps branch and role scoping identical to the main directory.
func (s *Service) SearchMembers(ctx context.Context, actor Actor, branchID, query string, limit int) ([]Member, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return []Member{}, nil
	}
	if limit <= 0 || limit > 25 {
		limit = 8
	}
	members, err := s.ListMembers(ctx, actor, branchID, query)
	if err != nil {
		return nil, err
	}
	if len(members) > limit {
		members = members[:limit]
	}
	return members, nil
}

func (s *Service) GetMember(ctx context.Context, actor Actor, memberID string) (Member, error) {
	if !actor.Authenticated {
		return Member{}, ErrUnauthenticated
	}
	member, err := s.store.GetMember(ctx, memberID)
	if err != nil {
		return Member{}, err
	}
	if !canAccessBranch(actor, member.HomeBranchID) {
		return Member{}, ErrForbidden
	}
	return maskMemberForRole(decorateMember(member, s.now().UTC()), actor.Role), nil
}

func (s *Service) GetMemberProfile(ctx context.Context, actor Actor, memberID string) (MemberProfile, error) {
	member, err := s.GetMember(ctx, actor, memberID)
	if err != nil {
		return MemberProfile{}, err
	}
	branch, err := s.store.GetBranch(ctx, member.HomeBranchID)
	if err != nil {
		return MemberProfile{}, err
	}
	confirmations, err := s.store.ListCashConfirmationsByMember(ctx, member.ID)
	if err != nil {
		return MemberProfile{}, err
	}
	auditEvents, err := s.store.ListAuditEventsBySubject(ctx, member.ID)
	if err != nil {
		return MemberProfile{}, err
	}

	timeline := []MemberTimelineEvent{{ID: "registered-" + member.ID, Type: "MEMBER_REGISTERED", Label: "Member didaftarkan", Detail: "Cabang asal " + branch.Name, At: member.RegisteredAt}}
	if member.FirstActivatedAt != nil {
		timeline = append(timeline, MemberTimelineEvent{ID: "activated-" + member.ID, Type: "MEMBERSHIP_ACTIVATED", Label: "Membership pertama aktif", Detail: member.Membership.PlanName, At: *member.FirstActivatedAt})
	}
	if member.LastVisitAt != nil {
		timeline = append(timeline, MemberTimelineEvent{ID: "visit-" + member.ID, Type: "LAST_VISIT", Label: "Kunjungan terakhir", Detail: branch.Name, At: *member.LastVisitAt})
	}
	for _, event := range auditEvents {
		timeline = append(timeline, MemberTimelineEvent{ID: event.ID, Type: event.Action, Label: auditLabel(event.Action), Detail: event.Reason, ActorID: event.ActorID, At: event.At})
	}
	sort.Slice(timeline, func(i, j int) bool { return timeline[i].At.After(timeline[j].At) })
	return MemberProfile{Member: member, HomeBranch: branch, CashConfirmations: confirmations, Timeline: timeline}, nil
}

func (s *Service) RegisterMember(
	ctx context.Context,
	actor Actor,
	input RegisterMemberInput,
) (Member, error) {
	if !actor.Authenticated {
		return Member{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin && actor.Role != RoleAreaManager &&
		actor.Role != RoleBranchAdmin && actor.Role != RoleFrontDesk {
		return Member{}, ErrForbidden
	}
	if !canAccessBranch(actor, input.HomeBranchID) {
		return Member{}, ErrForbidden
	}
	if strings.TrimSpace(input.FullName) == "" || strings.TrimSpace(input.Phone) == "" ||
		strings.TrimSpace(input.PlanCode) == "" {
		return Member{}, ErrInvalidInput
	}
	if _, err := s.store.GetBranch(ctx, input.HomeBranchID); err != nil {
		return Member{}, err
	}
	plan, err := s.store.GetPlan(ctx, input.PlanCode)
	if err != nil || !plan.Active {
		return Member{}, ErrInvalidInput
	}

	now := s.now().UTC()
	startsOn := input.StartsOn.UTC()
	if input.StartsOn.IsZero() {
		startsOn = now
	}
	expiresOn := input.ExpiresOn.UTC()
	if input.ExpiresOn.IsZero() {
		expiresOn = startsOn.AddDate(0, 0, plan.DurationDays)
	}
	if !expiresOn.After(startsOn) {
		return Member{}, ErrInvalidInput
	}
	id := newID("mem")
	member := Member{
		ID:               id,
		MemberNumber:     fmt.Sprintf("GO-%06d", now.UnixNano()%1_000_000),
		FullName:         strings.TrimSpace(input.FullName),
		PreferredName:    preferredName(input),
		Phone:            strings.TrimSpace(input.Phone),
		Email:            strings.TrimSpace(input.Email),
		HomeBranchID:     input.HomeBranchID,
		Status:           MemberRegistered,
		RegisteredAt:     now,
		RetentionRisk:    "NEW",
		FingerprintState: "NOT_ENROLLED",
		Membership: Membership{
			ID:        newID("mship"),
			PlanCode:  plan.Code,
			PlanName:  plan.Name,
			Status:    MembershipPendingCash,
			StartsOn:  startsOn,
			ExpiresOn: expiresOn,
		},
	}
	if err := s.store.SaveMember(ctx, member); err != nil {
		return Member{}, err
	}
	return member, nil
}

func (s *Service) ConfirmCash(
	ctx context.Context,
	actor Actor,
	memberID string,
	idempotencyKey string,
	input ConfirmCashInput,
) (Member, CashConfirmation, error) {
	if !actor.Authenticated {
		return Member{}, CashConfirmation{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin && actor.Role != RoleAreaManager &&
		actor.Role != RoleBranchAdmin && actor.Role != RoleFrontDesk {
		return Member{}, CashConfirmation{}, ErrForbidden
	}
	if strings.TrimSpace(idempotencyKey) == "" || strings.TrimSpace(input.BranchID) == "" {
		return Member{}, CashConfirmation{}, ErrInvalidInput
	}
	if !canAccessBranch(actor, input.BranchID) {
		return Member{}, CashConfirmation{}, ErrForbidden
	}
	if existing, found, err := s.store.GetCashConfirmationByKey(ctx, idempotencyKey); err != nil {
		return Member{}, CashConfirmation{}, err
	} else if found {
		if existing.MemberID != memberID || existing.BranchID != input.BranchID {
			return Member{}, CashConfirmation{}, ErrConflict
		}
		member, getErr := s.store.GetMember(ctx, existing.MemberID)
		return member, existing, getErr
	}

	member, err := s.store.GetMember(ctx, memberID)
	if err != nil {
		return Member{}, CashConfirmation{}, err
	}
	if member.HomeBranchID != input.BranchID || !canAccessBranch(actor, member.HomeBranchID) {
		return Member{}, CashConfirmation{}, ErrForbidden
	}
	if member.Membership.Status != MembershipPendingCash {
		return Member{}, CashConfirmation{}, ErrConflict
	}

	now := s.now().UTC()
	receivedAt := input.ReceivedAt.UTC()
	if input.ReceivedAt.IsZero() {
		receivedAt = now
	}
	confirmation := CashConfirmation{
		ID:             newID("cash"),
		IdempotencyKey: idempotencyKey,
		MemberID:       member.ID,
		MembershipID:   member.Membership.ID,
		BranchID:       input.BranchID,
		ActorID:        actor.ID,
		AmountIDR:      input.AmountIDR,
		ReceiptNumber:  strings.TrimSpace(input.ReceiptNumber),
		Notes:          strings.TrimSpace(input.Notes),
		ReceivedAt:     receivedAt,
		RecordedAt:     now,
	}

	member.Membership.CashConfirmed = true
	member.Membership.CashConfirmedAt = &now
	if member.Membership.StartsOn.After(now) {
		member.Membership.Status = MembershipScheduled
	} else {
		member.Membership.Status = MembershipActive
		member.Status = MemberActive
		member.CurrentActiveSince = &now
		if member.FirstActivatedAt == nil {
			member.FirstActivatedAt = &now
		}
	}

	audit := AuditEvent{
		ID:        newID("audit"),
		ActorID:   actor.ID,
		Action:    "cash.confirmed",
		SubjectID: member.ID,
		BranchID:  input.BranchID,
		At:        now,
		Metadata: map[string]any{
			"membershipId":   member.Membership.ID,
			"confirmationId": confirmation.ID,
		},
	}
	if err := s.store.SaveCashConfirmation(ctx, confirmation, member, audit); err != nil {
		if err == ErrConflict {
			existing, found, lookupErr := s.store.GetCashConfirmationByKey(ctx, idempotencyKey)
			if lookupErr == nil && found {
				current, memberErr := s.store.GetMember(ctx, existing.MemberID)
				return current, existing, memberErr
			}
		}
		return Member{}, CashConfirmation{}, err
	}
	return member, confirmation, nil
}

func (s *Service) Dashboard(ctx context.Context, actor Actor, branchID string) (DashboardSummary, error) {
	members, err := s.ListMembers(ctx, actor, branchID, "")
	if err != nil {
		return DashboardSummary{}, err
	}
	summary := DashboardSummary{RetentionRate: 91.8}
	for _, member := range members {
		if member.Status == MemberActive {
			summary.ActiveMembers++
		}
		if member.Membership.Status == MembershipPendingCash {
			summary.PendingCash++
		}
		if member.RetentionRisk == "HIGH" {
			summary.AtRiskMembers++
		}
		summary.VisitsToday += min(member.Visits30Days, 1)
	}
	summary.CashConfirmedToday = 4
	summary.Occupancy = summary.VisitsToday + 18
	summary.OccupancyCapacity = 160
	if branchID != "" {
		if branch, branchErr := s.store.GetBranch(ctx, branchID); branchErr == nil {
			summary.OccupancyCapacity = branch.Capacity
		}
	}
	return summary, nil
}

func (s *Service) loadManageableMember(ctx context.Context, actor Actor, memberID string) (Member, error) {
	if !actor.Authenticated {
		return Member{}, ErrUnauthenticated
	}
	member, err := s.store.GetMember(ctx, memberID)
	if err != nil {
		return Member{}, err
	}
	if !canAccessBranch(actor, member.HomeBranchID) {
		return Member{}, ErrForbidden
	}
	return member, nil
}

func (s *Service) RenewMembership(ctx context.Context, actor Actor, memberID string, input RenewMembershipInput) (Member, error) {
	member, err := s.loadManageableMember(ctx, actor, memberID)
	if err != nil {
		return Member{}, err
	}
	if !canManageMembership(actor) {
		return Member{}, ErrForbidden
	}
	if strings.TrimSpace(input.Reason) == "" {
		return Member{}, ErrInvalidInput
	}
	now := s.now().UTC()
	if input.ExpiresOn.IsZero() || !input.ExpiresOn.After(now) {
		return Member{}, ErrInvalidInput
	}
	effective := decorateMember(member, now)
	if effective.Membership.Status != MembershipActive && effective.Membership.Status != MembershipExpired {
		return Member{}, ErrConflict
	}
	wasActive := effective.Membership.Status == MembershipActive
	member.Membership.ExpiresOn = input.ExpiresOn.UTC()
	if strings.TrimSpace(input.PlanCode) != "" {
		plan, err := s.store.GetPlan(ctx, input.PlanCode)
		if err != nil || !plan.Active {
			return Member{}, ErrInvalidInput
		}
		member.Membership.PlanCode = plan.Code
		member.Membership.PlanName = plan.Name
	}
	member.Membership.Status = MembershipActive
	member.Membership.FrozenAt = nil
	member.Membership.FreezeEndsOn = nil
	member.Membership.CancelledAt = nil
	member.Membership.InGrace = false
	member.Status = MemberActive
	if !wasActive || member.CurrentActiveSince == nil {
		member.CurrentActiveSince = &now
	}
	if member.FirstActivatedAt == nil {
		member.FirstActivatedAt = &now
	}
	meta := map[string]any{"expiresOn": member.Membership.ExpiresOn}
	if strings.TrimSpace(input.ReceiptNumber) != "" {
		meta["receiptNumber"] = strings.TrimSpace(input.ReceiptNumber)
	}
	return s.commitMembership(ctx, actor, member, "membership.renewed", input.Reason, meta, now)
}

func (s *Service) FreezeMembership(ctx context.Context, actor Actor, memberID string, input FreezeMembershipInput) (Member, error) {
	member, err := s.loadManageableMember(ctx, actor, memberID)
	if err != nil {
		return Member{}, err
	}
	if !canManageMembership(actor) {
		return Member{}, ErrForbidden
	}
	if strings.TrimSpace(input.Reason) == "" || input.Days <= 0 || input.Days > MaxFreezeDays {
		return Member{}, ErrInvalidInput
	}
	now := s.now().UTC()
	if decorateMember(member, now).Membership.Status != MembershipActive {
		return Member{}, ErrConflict
	}
	freezeEnds := now.AddDate(0, 0, input.Days)
	member.Membership.Status = MembershipFrozen
	member.Membership.FrozenAt = &now
	member.Membership.FreezeEndsOn = &freezeEnds
	member.Membership.ExpiresOn = member.Membership.ExpiresOn.AddDate(0, 0, input.Days)
	member.Status = MemberInactive
	member.CurrentActiveSince = nil
	meta := map[string]any{"days": input.Days, "freezeEndsOn": freezeEnds, "expiresOn": member.Membership.ExpiresOn}
	return s.commitMembership(ctx, actor, member, "membership.frozen", input.Reason, meta, now)
}

func (s *Service) UnfreezeMembership(ctx context.Context, actor Actor, memberID, reason string) (Member, error) {
	member, err := s.loadManageableMember(ctx, actor, memberID)
	if err != nil {
		return Member{}, err
	}
	if !canManageMembership(actor) {
		return Member{}, ErrForbidden
	}
	if strings.TrimSpace(reason) == "" {
		return Member{}, ErrInvalidInput
	}
	if member.Membership.Status != MembershipFrozen {
		return Member{}, ErrConflict
	}
	now := s.now().UTC()
	if member.Membership.FreezeEndsOn != nil && member.Membership.FreezeEndsOn.After(now) {
		remaining := int(math.Ceil(member.Membership.FreezeEndsOn.Sub(now).Hours() / 24))
		member.Membership.ExpiresOn = member.Membership.ExpiresOn.AddDate(0, 0, -remaining)
	}
	member.Membership.Status = MembershipActive
	member.Membership.FrozenAt = nil
	member.Membership.FreezeEndsOn = nil
	member.Status = MemberActive
	member.CurrentActiveSince = &now
	meta := map[string]any{"expiresOn": member.Membership.ExpiresOn}
	return s.commitMembership(ctx, actor, member, "membership.unfrozen", reason, meta, now)
}

func (s *Service) CancelMembership(ctx context.Context, actor Actor, memberID, reason string) (Member, error) {
	member, err := s.loadManageableMember(ctx, actor, memberID)
	if err != nil {
		return Member{}, err
	}
	if !canCancelMembership(actor) {
		return Member{}, ErrForbidden
	}
	if strings.TrimSpace(reason) == "" {
		return Member{}, ErrInvalidInput
	}
	if member.Membership.Status == MembershipCancelled {
		return Member{}, ErrConflict
	}
	now := s.now().UTC()
	member.Membership.Status = MembershipCancelled
	member.Membership.CancelledAt = &now
	member.Membership.FrozenAt = nil
	member.Membership.FreezeEndsOn = nil
	member.Status = MemberInactive
	member.CurrentActiveSince = nil
	return s.commitMembership(ctx, actor, member, "membership.cancelled", reason, map[string]any{}, now)
}

func (s *Service) ReactivateMembership(ctx context.Context, actor Actor, memberID string, input ReactivateMembershipInput) (Member, error) {
	member, err := s.loadManageableMember(ctx, actor, memberID)
	if err != nil {
		return Member{}, err
	}
	if !canManageMembership(actor) {
		return Member{}, ErrForbidden
	}
	if strings.TrimSpace(input.Reason) == "" {
		return Member{}, ErrInvalidInput
	}
	now := s.now().UTC()
	if input.ExpiresOn.IsZero() || !input.ExpiresOn.After(now) {
		return Member{}, ErrInvalidInput
	}
	if member.Membership.Status != MembershipCancelled {
		return Member{}, ErrConflict
	}
	member.Membership.Status = MembershipActive
	member.Membership.CancelledAt = nil
	member.Membership.StartsOn = now
	member.Membership.ExpiresOn = input.ExpiresOn.UTC()
	if strings.TrimSpace(input.PlanCode) != "" {
		plan, err := s.store.GetPlan(ctx, input.PlanCode)
		if err != nil || !plan.Active {
			return Member{}, ErrInvalidInput
		}
		member.Membership.PlanCode = plan.Code
		member.Membership.PlanName = plan.Name
	}
	member.Status = MemberActive
	member.CurrentActiveSince = &now
	if member.FirstActivatedAt == nil {
		member.FirstActivatedAt = &now
	}
	meta := map[string]any{"expiresOn": member.Membership.ExpiresOn}
	return s.commitMembership(ctx, actor, member, "membership.reactivated", input.Reason, meta, now)
}

func (s *Service) commitMembership(ctx context.Context, actor Actor, member Member, action, reason string, meta map[string]any, now time.Time) (Member, error) {
	if meta == nil {
		meta = map[string]any{}
	}
	meta["membershipId"] = member.Membership.ID
	meta["status"] = string(member.Membership.Status)
	audit := AuditEvent{
		ID:        newID("audit"),
		ActorID:   actor.ID,
		Action:    action,
		SubjectID: member.ID,
		BranchID:  member.HomeBranchID,
		Reason:    strings.TrimSpace(reason),
		At:        now,
		Metadata:  meta,
	}
	if err := s.store.SaveMemberWithAudit(ctx, member, audit); err != nil {
		return Member{}, err
	}
	return decorateMember(member, now), nil
}

func (s *Service) RequestCashReversal(ctx context.Context, actor Actor, memberID string, input RequestCashReversalInput) (ApprovalRequest, error) {
	if !actor.Authenticated {
		return ApprovalRequest{}, ErrUnauthenticated
	}
	if !canHandleCash(actor) {
		return ApprovalRequest{}, ErrForbidden
	}
	if strings.TrimSpace(input.Reason) == "" || strings.TrimSpace(input.ConfirmationID) == "" {
		return ApprovalRequest{}, ErrInvalidInput
	}
	confirmation, err := s.store.GetCashConfirmationByID(ctx, input.ConfirmationID)
	if err != nil {
		return ApprovalRequest{}, err
	}
	if confirmation.MemberID != memberID {
		return ApprovalRequest{}, ErrNotFound
	}
	if !canAccessBranch(actor, confirmation.BranchID) {
		return ApprovalRequest{}, ErrForbidden
	}
	if confirmation.ReversedAt != nil {
		return ApprovalRequest{}, ErrConflict
	}
	existing, err := s.store.ListApprovalRequests(ctx)
	if err != nil {
		return ApprovalRequest{}, err
	}
	for _, request := range existing {
		if request.TargetID == confirmation.ID && request.Status == ApprovalPending {
			return ApprovalRequest{}, ErrConflict
		}
	}
	now := s.now().UTC()
	request := ApprovalRequest{
		ID:          newID("apr"),
		Type:        ApprovalTypeCashReversal,
		Status:      ApprovalPending,
		SubjectID:   confirmation.MemberID,
		BranchID:    confirmation.BranchID,
		TargetID:    confirmation.ID,
		Reason:      strings.TrimSpace(input.Reason),
		RequestedBy: actor.ID,
		RequestedAt: now,
		Metadata:    map[string]any{"amountIdr": confirmation.AmountIDR, "receiptNumber": confirmation.ReceiptNumber},
	}
	if err := s.store.CreateApprovalRequest(ctx, request); err != nil {
		return ApprovalRequest{}, err
	}
	return request, nil
}

func (s *Service) ListApprovals(ctx context.Context, actor Actor, status string) ([]ApprovalRequest, error) {
	if !actor.Authenticated {
		return nil, ErrUnauthenticated
	}
	if !canApprove(actor) {
		return nil, ErrForbidden
	}
	all, err := s.store.ListApprovalRequests(ctx)
	if err != nil {
		return nil, err
	}
	filtered := make([]ApprovalRequest, 0, len(all))
	for _, request := range all {
		if !canAccessBranch(actor, request.BranchID) {
			continue
		}
		if status != "" && string(request.Status) != status {
			continue
		}
		filtered = append(filtered, request)
	}
	return filtered, nil
}

func (s *Service) ApproveCashReversal(ctx context.Context, actor Actor, requestID, decisionReason string) (ApprovalRequest, error) {
	request, err := s.loadDecidableRequest(ctx, actor, requestID)
	if err != nil {
		return ApprovalRequest{}, err
	}
	if request.Type != ApprovalTypeCashReversal {
		return ApprovalRequest{}, ErrConflict
	}
	confirmation, err := s.store.GetCashConfirmationByID(ctx, request.TargetID)
	if err != nil {
		return ApprovalRequest{}, err
	}
	now := s.now().UTC()
	confirmation.ReversedAt = &now
	confirmation.ReversedBy = actor.ID
	confirmation.ReversalReason = request.Reason
	request.Status = ApprovalApproved
	request.DecidedBy = actor.ID
	request.DecidedAt = &now
	request.DecisionReason = strings.TrimSpace(decisionReason)
	audit := AuditEvent{
		ID:        newID("audit"),
		ActorID:   actor.ID,
		Action:    "cash.reversed",
		SubjectID: confirmation.MemberID,
		BranchID:  confirmation.BranchID,
		Reason:    request.Reason,
		At:        now,
		Metadata:  map[string]any{"confirmationId": confirmation.ID, "approvalId": request.ID, "decisionReason": request.DecisionReason},
	}
	if err := s.store.ApplyCashReversal(ctx, request, confirmation, audit); err != nil {
		return ApprovalRequest{}, err
	}
	return request, nil
}

func (s *Service) RejectApproval(ctx context.Context, actor Actor, requestID, decisionReason string) (ApprovalRequest, error) {
	if strings.TrimSpace(decisionReason) == "" {
		return ApprovalRequest{}, ErrInvalidInput
	}
	request, err := s.loadDecidableRequest(ctx, actor, requestID)
	if err != nil {
		return ApprovalRequest{}, err
	}
	now := s.now().UTC()
	request.Status = ApprovalRejected
	request.DecidedBy = actor.ID
	request.DecidedAt = &now
	request.DecisionReason = strings.TrimSpace(decisionReason)
	if err := s.store.UpdateApprovalRequest(ctx, request); err != nil {
		return ApprovalRequest{}, err
	}
	return request, nil
}

func (s *Service) loadDecidableRequest(ctx context.Context, actor Actor, requestID string) (ApprovalRequest, error) {
	if !actor.Authenticated {
		return ApprovalRequest{}, ErrUnauthenticated
	}
	if !canApprove(actor) {
		return ApprovalRequest{}, ErrForbidden
	}
	request, err := s.store.GetApprovalRequest(ctx, requestID)
	if err != nil {
		return ApprovalRequest{}, err
	}
	if !canAccessBranch(actor, request.BranchID) {
		return ApprovalRequest{}, ErrForbidden
	}
	if request.Status != ApprovalPending {
		return ApprovalRequest{}, ErrConflict
	}
	if request.RequestedBy == actor.ID {
		return ApprovalRequest{}, ErrForbidden
	}
	return request, nil
}

func (s *Service) ListPlans(ctx context.Context, actor Actor) ([]Plan, error) {
	if !actor.Authenticated {
		return nil, ErrUnauthenticated
	}
	return s.store.ListPlans(ctx)
}

func (s *Service) CreatePlan(ctx context.Context, actor Actor, input CreatePlanInput) (Plan, error) {
	if !actor.Authenticated {
		return Plan{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin {
		return Plan{}, ErrForbidden
	}
	code := strings.ToUpper(strings.TrimSpace(input.Code))
	if code == "" || strings.TrimSpace(input.Name) == "" || input.DurationDays <= 0 || input.PriceIDR < 0 {
		return Plan{}, ErrInvalidInput
	}
	if _, err := s.store.GetPlan(ctx, code); err == nil {
		return Plan{}, ErrConflict
	}
	plan := Plan{Code: code, Name: strings.TrimSpace(input.Name), DurationDays: input.DurationDays, PriceIDR: input.PriceIDR, Active: true}
	if err := s.store.SavePlan(ctx, plan); err != nil {
		return Plan{}, err
	}
	return plan, nil
}

func (s *Service) UpdatePlan(ctx context.Context, actor Actor, code string, input UpdatePlanInput) (Plan, error) {
	if !actor.Authenticated {
		return Plan{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin {
		return Plan{}, ErrForbidden
	}
	plan, err := s.store.GetPlan(ctx, code)
	if err != nil {
		return Plan{}, err
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return Plan{}, ErrInvalidInput
		}
		plan.Name = name
	}
	if input.DurationDays != nil {
		if *input.DurationDays <= 0 {
			return Plan{}, ErrInvalidInput
		}
		plan.DurationDays = *input.DurationDays
	}
	if input.PriceIDR != nil {
		if *input.PriceIDR < 0 {
			return Plan{}, ErrInvalidInput
		}
		plan.PriceIDR = *input.PriceIDR
	}
	if input.Active != nil {
		plan.Active = *input.Active
	}
	if err := s.store.SavePlan(ctx, plan); err != nil {
		return Plan{}, err
	}
	return plan, nil
}

func (s *Service) ListDocuments(ctx context.Context, actor Actor) ([]Document, error) {
	if !actor.Authenticated {
		return nil, ErrUnauthenticated
	}
	return s.store.ListDocuments(ctx)
}

func (s *Service) PublishDocument(ctx context.Context, actor Actor, input PublishDocumentInput) (Document, error) {
	if !actor.Authenticated {
		return Document{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin {
		return Document{}, ErrForbidden
	}
	code := strings.TrimSpace(input.Code)
	if code == "" || strings.TrimSpace(input.Title) == "" || strings.TrimSpace(input.Body) == "" {
		return Document{}, ErrInvalidInput
	}
	latest, found, err := s.store.GetLatestDocument(ctx, code)
	if err != nil {
		return Document{}, err
	}
	version := 1
	if found {
		version = latest.Version + 1
	}
	doc := Document{
		Code:        code,
		Version:     version,
		Title:       strings.TrimSpace(input.Title),
		Category:    strings.TrimSpace(input.Category),
		Body:        input.Body,
		Required:    input.Required,
		Checksum:    checksum(input.Body),
		Active:      true,
		PublishedAt: s.now().UTC(),
	}
	if err := s.store.PutDocumentVersion(ctx, doc); err != nil {
		return Document{}, err
	}
	return doc, nil
}

func (s *Service) SetDocumentActive(ctx context.Context, actor Actor, code string, active bool) (Document, error) {
	if !actor.Authenticated {
		return Document{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin {
		return Document{}, ErrForbidden
	}
	latest, found, err := s.store.GetLatestDocument(ctx, code)
	if err != nil {
		return Document{}, err
	}
	if !found {
		return Document{}, ErrNotFound
	}
	latest.Active = active
	if err := s.store.PutDocumentVersion(ctx, latest); err != nil {
		return Document{}, err
	}
	return latest, nil
}

func (s *Service) RecordConsent(ctx context.Context, actor Actor, memberID string, input RecordConsentInput) (ConsentRecord, error) {
	member, err := s.loadManageableMember(ctx, actor, memberID)
	if err != nil {
		return ConsentRecord{}, err
	}
	if !canManageMembership(actor) {
		return ConsentRecord{}, ErrForbidden
	}
	doc, found, err := s.store.GetLatestDocument(ctx, strings.TrimSpace(input.DocumentCode))
	if err != nil {
		return ConsentRecord{}, err
	}
	if !found || !doc.Active {
		return ConsentRecord{}, ErrInvalidInput
	}
	now := s.now().UTC()
	method := strings.TrimSpace(input.Method)
	if method == "" {
		method = "in_person_assisted"
	}
	record := ConsentRecord{
		ID:              newID("consent"),
		MemberID:        member.ID,
		DocumentCode:    doc.Code,
		DocumentVersion: doc.Version,
		DocumentTitle:   doc.Title,
		Method:          method,
		Checksum:        doc.Checksum,
		ActorID:         actor.ID,
		ConsentedAt:     now,
	}
	audit := AuditEvent{
		ID:        newID("audit"),
		ActorID:   actor.ID,
		Action:    "consent.recorded",
		SubjectID: member.ID,
		BranchID:  member.HomeBranchID,
		Reason:    doc.Title,
		At:        now,
		Metadata:  map[string]any{"documentCode": doc.Code, "documentVersion": doc.Version, "method": method},
	}
	if err := s.store.PutConsent(ctx, record, audit); err != nil {
		return ConsentRecord{}, err
	}
	return record, nil
}

func (s *Service) MemberConsents(ctx context.Context, actor Actor, memberID string) ([]MemberConsentStatus, error) {
	member, err := s.loadManageableMember(ctx, actor, memberID)
	if err != nil {
		return nil, err
	}
	docs, err := s.store.ListDocuments(ctx)
	if err != nil {
		return nil, err
	}
	consents, err := s.store.ListConsentsByMember(ctx, member.ID)
	if err != nil {
		return nil, err
	}
	best := make(map[string]ConsentRecord)
	for _, consent := range consents {
		if current, ok := best[consent.DocumentCode]; !ok || consent.DocumentVersion > current.DocumentVersion {
			best[consent.DocumentCode] = consent
		}
	}
	result := make([]MemberConsentStatus, 0)
	for _, doc := range docs {
		if !doc.Active {
			continue
		}
		status := MemberConsentStatus{Code: doc.Code, Title: doc.Title, Category: doc.Category, Version: doc.Version, Required: doc.Required, Status: ConsentOutstanding}
		if consent, ok := best[doc.Code]; ok {
			status.ConsentedVersion = consent.DocumentVersion
			at := consent.ConsentedAt
			status.ConsentedAt = &at
			if consent.DocumentVersion >= doc.Version {
				status.Status = ConsentConsented
			} else {
				status.Status = ConsentSuperseded
			}
		}
		result = append(result, status)
	}
	return result, nil
}

// EnsureDefaultDocuments seeds the initial consent documents when none exist.
func (s *Service) EnsureDefaultDocuments(ctx context.Context) error {
	existing, err := s.store.ListDocuments(ctx)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}
	now := s.now().UTC()
	for _, doc := range DefaultDocuments() {
		doc.Version = 1
		doc.Active = true
		doc.Checksum = checksum(doc.Body)
		doc.PublishedAt = now
		if err := s.store.PutDocumentVersion(ctx, doc); err != nil {
			return err
		}
	}
	return nil
}

func checksum(body string) string {
	sum := sha256.Sum256([]byte(body))
	return hex.EncodeToString(sum[:])
}

// EnsureDefaultPlans seeds the initial catalog when it is still empty.
func (s *Service) EnsureDefaultPlans(ctx context.Context) error {
	existing, err := s.store.ListPlans(ctx)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}
	for _, plan := range DefaultPlans() {
		if err := s.store.SavePlan(ctx, plan); err != nil {
			return err
		}
	}
	return nil
}

func canHandleCash(actor Actor) bool {
	switch actor.Role {
	case RoleSuperadmin, RoleAreaManager, RoleBranchAdmin, RoleFrontDesk:
		return true
	}
	return false
}

func canApprove(actor Actor) bool {
	switch actor.Role {
	case RoleSuperadmin, RoleAreaManager, RoleBranchAdmin:
		return true
	}
	return false
}

func canManageMembership(actor Actor) bool {
	switch actor.Role {
	case RoleSuperadmin, RoleAreaManager, RoleBranchAdmin, RoleFrontDesk:
		return true
	}
	return false
}

func canCancelMembership(actor Actor) bool {
	switch actor.Role {
	case RoleSuperadmin, RoleAreaManager, RoleBranchAdmin:
		return true
	}
	return false
}

func auditLabel(action string) string {
	switch action {
	case "cash.confirmed":
		return "Pembayaran cash dikonfirmasi"
	case "membership.renewed":
		return "Membership diperpanjang"
	case "membership.frozen":
		return "Membership dibekukan"
	case "membership.unfrozen":
		return "Pembekuan dibuka"
	case "membership.cancelled":
		return "Membership dibatalkan"
	case "membership.reactivated":
		return "Membership diaktifkan kembali"
	case "cash.reversed":
		return "Pembayaran cash dibatalkan"
	case "consent.recorded":
		return "Consent dokumen direkam"
	default:
		return action
	}
}

func decorateMember(member Member, now time.Time) Member {
	if member.Membership.Status == MembershipActive && now.After(member.Membership.ExpiresOn) {
		member.Membership.Status = MembershipExpired
		if member.Status == MemberActive {
			member.Status = MemberInactive
		}
	}
	if member.Membership.Status == MembershipExpired {
		member.Membership.InGrace = !now.After(member.Membership.ExpiresOn.Add(MembershipGracePeriod))
	}
	return member
}

func canAccessBranch(actor Actor, branchID string) bool {
	if actor.Role == RoleSuperadmin {
		return true
	}
	for _, scoped := range actor.BranchScope {
		if scoped == branchID {
			return true
		}
	}
	return false
}

func maskMemberForRole(member Member, role Role) Member {
	if role == RoleTrainer {
		member.Phone = maskPhone(member.Phone)
		member.Email = ""
	}
	return member
}

func maskPhone(value string) string {
	if len(value) < 6 {
		return "••••"
	}
	return value[:4] + "••••" + value[len(value)-3:]
}

func preferredName(input RegisterMemberInput) string {
	if value := strings.TrimSpace(input.PreferredName); value != "" {
		return value
	}
	parts := strings.Fields(input.FullName)
	if len(parts) == 0 {
		return "Member"
	}
	return parts[0]
}

var idSeq uint64

func newID(prefix string) string {
	// UnixNano alone can collide when several IDs are minted within the same
	// clock tick (coarse timer resolution), so add a process-wide sequence.
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixNano(), atomic.AddUint64(&idSeq, 1))
}
