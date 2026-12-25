package gym

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestConfirmCashActivatesMemberAndIsIdempotent(t *testing.T) {
	fixedNow := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	store := NewMemoryStore()
	store.AddBranch(Branch{ID: "branch-a", Name: "Branch A", Status: BranchActive})
	store.AddMember(Member{
		ID: "member-a", HomeBranchID: "branch-a", Status: MemberRegistered,
		Membership: Membership{
			ID: "membership-a", Status: MembershipPendingCash,
			StartsOn: fixedNow.Add(-time.Hour), ExpiresOn: fixedNow.AddDate(0, 1, 0),
		},
	})
	service := NewService(store, func() time.Time { return fixedNow })
	actor := Actor{ID: "staff-a", Role: RoleFrontDesk, BranchScope: []string{"branch-a"}, Authenticated: true}
	input := ConfirmCashInput{BranchID: "branch-a", AmountIDR: 350_000}

	member, first, err := service.ConfirmCash(context.Background(), actor, "member-a", "request-1", input)
	if err != nil {
		t.Fatalf("confirm cash: %v", err)
	}
	if member.Status != MemberActive || member.Membership.Status != MembershipActive {
		t.Fatalf("expected active status, got member=%s membership=%s", member.Status, member.Membership.Status)
	}
	if member.FirstActivatedAt == nil || member.CurrentActiveSince == nil {
		t.Fatal("activation timestamps must be recorded")
	}

	_, second, err := service.ConfirmCash(context.Background(), actor, "member-a", "request-1", input)
	if err != nil {
		t.Fatalf("repeat confirmation must be idempotent: %v", err)
	}
	if first.ID != second.ID {
		t.Fatalf("expected same confirmation, got %q and %q", first.ID, second.ID)
	}
}

func TestConfirmCashRejectsReusedKeyForAnotherMember(t *testing.T) {
	fixedNow := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	store := NewMemoryStore()
	store.AddBranch(Branch{ID: "branch-a", Name: "Branch A", Status: BranchActive})
	for _, id := range []string{"member-a", "member-b"} {
		store.AddMember(Member{
			ID: id, HomeBranchID: "branch-a", Status: MemberRegistered,
			Membership: Membership{
				ID: "membership-" + id, Status: MembershipPendingCash,
				StartsOn: fixedNow.Add(-time.Hour), ExpiresOn: fixedNow.AddDate(0, 1, 0),
			},
		})
	}
	service := NewService(store, func() time.Time { return fixedNow })
	actor := Actor{ID: "staff-a", Role: RoleFrontDesk, BranchScope: []string{"branch-a"}, Authenticated: true}
	input := ConfirmCashInput{BranchID: "branch-a", AmountIDR: 350_000}

	if _, _, err := service.ConfirmCash(context.Background(), actor, "member-a", "shared-key", input); err != nil {
		t.Fatalf("first confirmation failed: %v", err)
	}
	if _, _, err := service.ConfirmCash(context.Background(), actor, "member-b", "shared-key", input); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict, got %v", err)
	}
}

func TestConfirmCashRejectsActorOutsideBranchScope(t *testing.T) {
	store := NewMemoryStore()
	store.AddBranch(Branch{ID: "branch-a", Name: "Branch A", Status: BranchActive})
	store.AddMember(Member{ID: "member-a", HomeBranchID: "branch-a", Membership: Membership{Status: MembershipPendingCash}})
	service := NewService(store, time.Now)
	actor := Actor{ID: "staff-b", Role: RoleFrontDesk, BranchScope: []string{"branch-b"}, Authenticated: true}

	_, _, err := service.ConfirmCash(
		context.Background(), actor, "member-a", "request-2", ConfirmCashInput{BranchID: "branch-a"},
	)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestTrainerCannotConfirmCash(t *testing.T) {
	store := NewMemoryStore()
	service := NewService(store, time.Now)
	actor := Actor{ID: "trainer-a", Role: RoleTrainer, BranchScope: []string{"branch-a"}, Authenticated: true}

	_, _, err := service.ConfirmCash(
		context.Background(), actor, "member-a", "request-3", ConfirmCashInput{BranchID: "branch-a"},
	)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden, got %v", err)
	}
}

func TestPlanCatalogGovernsRegistration(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	store := NewMemoryStore()
	store.AddBranch(Branch{ID: "branch-a", Name: "Branch A", Status: BranchActive, Capacity: 100})
	service := NewService(store, func() time.Time { return now })
	admin := Actor{ID: "admin-1", Role: RoleSuperadmin, Authenticated: true}
	fd := Actor{ID: "fd-1", Role: RoleFrontDesk, BranchScope: []string{"branch-a"}, Authenticated: true}
	ctx := context.Background()

	if err := service.EnsureDefaultPlans(ctx); err != nil {
		t.Fatalf("seed plans: %v", err)
	}
	plans, err := service.ListPlans(ctx, fd)
	if err != nil || len(plans) != 3 {
		t.Fatalf("expected 3 seeded plans, got %d err=%v", len(plans), err)
	}

	if _, err := service.CreatePlan(ctx, fd, CreatePlanInput{Code: "X", Name: "X", DurationDays: 30}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("front desk must not create plan, got %v", err)
	}
	if _, err := service.CreatePlan(ctx, admin, CreatePlanInput{Code: "BASIC_1M", Name: "dup", DurationDays: 30}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate plan code should conflict, got %v", err)
	}

	// register without explicit expiry -> computed from plan duration, name from catalog
	member, err := service.RegisterMember(ctx, fd, RegisterMemberInput{FullName: "Baru", Phone: "0811", HomeBranchID: "branch-a", PlanCode: "BASIC_1M", StartsOn: now})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if member.Membership.PlanName != "Basic 1 Bulan" || !member.Membership.ExpiresOn.Equal(now.AddDate(0, 0, 30)) {
		t.Fatalf("unexpected membership: %+v", member.Membership)
	}

	// unknown plan rejected
	if _, err := service.RegisterMember(ctx, fd, RegisterMemberInput{FullName: "X", Phone: "1", HomeBranchID: "branch-a", PlanCode: "GHOST", StartsOn: now}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("unknown plan should be invalid, got %v", err)
	}

	// inactive plan rejected
	if _, err := service.UpdatePlan(ctx, admin, "BASIC_12M", UpdatePlanInput{Active: boolPtr(false)}); err != nil {
		t.Fatalf("deactivate plan: %v", err)
	}
	if _, err := service.RegisterMember(ctx, fd, RegisterMemberInput{FullName: "Y", Phone: "2", HomeBranchID: "branch-a", PlanCode: "BASIC_12M", StartsOn: now}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("inactive plan should be invalid, got %v", err)
	}
}

func boolPtr(v bool) *bool { return &v }

func TestConsentVersioningAndReConsent(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	store := NewMemoryStore()
	store.AddBranch(Branch{ID: "branch-a", Name: "Branch A", Status: BranchActive, Capacity: 100})
	store.AddMember(Member{ID: "member-a", HomeBranchID: "branch-a", FullName: "Test Member", Status: MemberRegistered,
		Membership: Membership{ID: "m-a", Status: MembershipPendingCash, StartsOn: now, ExpiresOn: now.AddDate(0, 1, 0)}})
	service := NewService(store, func() time.Time { return now })
	admin := Actor{ID: "admin-1", Role: RoleSuperadmin, Authenticated: true}
	fd := Actor{ID: "fd-1", Role: RoleFrontDesk, BranchScope: []string{"branch-a"}, Authenticated: true}
	trainer := Actor{ID: "tr-1", Role: RoleTrainer, BranchScope: []string{"branch-a"}, Authenticated: true}
	ctx := context.Background()

	if _, err := service.PublishDocument(ctx, admin, PublishDocumentInput{Code: "waiver", Title: "Waiver", Body: "v1", Required: true}); err != nil {
		t.Fatalf("publish v1: %v", err)
	}
	if _, err := service.PublishDocument(ctx, fd, PublishDocumentInput{Code: "x", Title: "X", Body: "b"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-superadmin publish should be forbidden, got %v", err)
	}

	// initially outstanding
	statuses, err := service.MemberConsents(ctx, fd, "member-a")
	if err != nil || len(statuses) != 1 || statuses[0].Status != ConsentOutstanding {
		t.Fatalf("expected outstanding, got %+v err=%v", statuses, err)
	}

	if _, err := service.RecordConsent(ctx, trainer, "member-a", RecordConsentInput{DocumentCode: "waiver"}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("trainer must not record consent, got %v", err)
	}
	if _, err := service.RecordConsent(ctx, fd, "member-a", RecordConsentInput{DocumentCode: "waiver"}); err != nil {
		t.Fatalf("record consent: %v", err)
	}
	statuses, _ = service.MemberConsents(ctx, fd, "member-a")
	if statuses[0].Status != ConsentConsented || statuses[0].ConsentedVersion != 1 {
		t.Fatalf("expected consented v1, got %+v", statuses[0])
	}

	// publish v2 -> superseded
	if _, err := service.PublishDocument(ctx, admin, PublishDocumentInput{Code: "waiver", Title: "Waiver", Body: "v2 material change", Required: true}); err != nil {
		t.Fatalf("publish v2: %v", err)
	}
	statuses, _ = service.MemberConsents(ctx, fd, "member-a")
	if statuses[0].Status != ConsentSuperseded || statuses[0].Version != 2 {
		t.Fatalf("expected superseded at v2, got %+v", statuses[0])
	}

	// re-consent -> consented v2
	if _, err := service.RecordConsent(ctx, fd, "member-a", RecordConsentInput{DocumentCode: "waiver"}); err != nil {
		t.Fatalf("re-consent: %v", err)
	}
	statuses, _ = service.MemberConsents(ctx, fd, "member-a")
	if statuses[0].Status != ConsentConsented || statuses[0].ConsentedVersion != 2 {
		t.Fatalf("expected consented v2, got %+v", statuses[0])
	}
}

func cashFixture(now time.Time) (*Service, *MemoryStore, CashConfirmation, Actor) {
	store := NewMemoryStore()
	store.AddBranch(Branch{ID: "branch-a", Name: "Branch A", Status: BranchActive, Capacity: 100})
	store.AddMember(Member{ID: "member-a", HomeBranchID: "branch-a", FullName: "Test Member", Status: MemberRegistered,
		Membership: Membership{ID: "membership-a", PlanCode: "BASIC_1M", PlanName: "Basic 1 Bulan", Status: MembershipPendingCash, StartsOn: now.Add(-time.Hour), ExpiresOn: now.AddDate(0, 1, 0)}})
	service := NewService(store, func() time.Time { return now })
	fd := Actor{ID: "fd-1", Role: RoleFrontDesk, BranchScope: []string{"branch-a"}, Authenticated: true}
	_, conf, err := service.ConfirmCash(context.Background(), fd, "member-a", "key-1", ConfirmCashInput{BranchID: "branch-a", AmountIDR: 350_000})
	if err != nil {
		panic(err)
	}
	return service, store, conf, fd
}

func TestCashReversalRequiresApprovalAndReverses(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, store, conf, fd := cashFixture(now)
	admin := Actor{ID: "admin-1", Role: RoleSuperadmin, Authenticated: true}
	ctx := context.Background()

	req, err := service.RequestCashReversal(ctx, fd, "member-a", RequestCashReversalInput{ConfirmationID: conf.ID, Reason: "salah input nominal"})
	if err != nil || req.Status != ApprovalPending {
		t.Fatalf("request reversal: %+v err=%v", req, err)
	}
	if _, err := service.RequestCashReversal(ctx, fd, "member-a", RequestCashReversalInput{ConfirmationID: conf.ID, Reason: "lagi"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate pending request should conflict, got %v", err)
	}
	if _, err := service.ApproveCashReversal(ctx, fd, req.ID, ""); !errors.Is(err, ErrForbidden) {
		t.Fatalf("front desk must not approve, got %v", err)
	}

	approved, err := service.ApproveCashReversal(ctx, admin, req.ID, "disetujui, uang dikembalikan")
	if err != nil || approved.Status != ApprovalApproved {
		t.Fatalf("approve: %+v err=%v", approved, err)
	}
	got, err := store.GetCashConfirmationByID(ctx, conf.ID)
	if err != nil || got.ReversedAt == nil || got.ReversedBy != "admin-1" {
		t.Fatalf("confirmation should be reversed: %+v err=%v", got, err)
	}
	if _, err := service.ApproveCashReversal(ctx, admin, req.ID, ""); !errors.Is(err, ErrConflict) {
		t.Fatalf("re-approving decided request should conflict, got %v", err)
	}
	events, _ := store.ListAuditEventsBySubject(ctx, "member-a")
	var found bool
	for _, e := range events {
		if e.Action == "cash.reversed" {
			found = true
		}
	}
	if !found {
		t.Fatal("expected cash.reversed audit event")
	}
}

func TestApproverCannotApproveOwnRequest(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, _, conf, _ := cashFixture(now)
	ctx := context.Background()
	branchAdmin := Actor{ID: "ba-1", Role: RoleBranchAdmin, BranchScope: []string{"branch-a"}, Authenticated: true}

	req, err := service.RequestCashReversal(ctx, branchAdmin, "member-a", RequestCashReversalInput{ConfirmationID: conf.ID, Reason: "koreksi"})
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if _, err := service.ApproveCashReversal(ctx, branchAdmin, req.ID, "ok"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("self-approval must be forbidden, got %v", err)
	}
}

func lifecycleFixture(now time.Time) (*Service, Actor) {
	store := NewMemoryStore()
	store.AddBranch(Branch{ID: "branch-a", Name: "Branch A", Status: BranchActive, Capacity: 100})
	store.AddMember(Member{
		ID: "member-a", HomeBranchID: "branch-a", FullName: "Test Member", Status: MemberActive,
		FirstActivatedAt: ptrTime(now.AddDate(0, -2, 0)), CurrentActiveSince: ptrTime(now.AddDate(0, -2, 0)),
		Membership: Membership{ID: "membership-a", PlanCode: "BASIC_1M", PlanName: "Basic 1 Bulan", Status: MembershipActive, StartsOn: now.AddDate(0, -2, 0), ExpiresOn: now.AddDate(0, 0, 10), CashConfirmed: true},
	})
	return NewService(store, func() time.Time { return now }), Actor{ID: "staff-a", Role: RoleFrontDesk, BranchScope: []string{"branch-a"}, Authenticated: true}
}

func TestFreezeExtendsExpiryAndUnfreezeRestores(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, actor := lifecycleFixture(now)
	ctx := context.Background()

	frozen, err := service.FreezeMembership(ctx, actor, "member-a", FreezeMembershipInput{Days: 14, Reason: "cuti kerja"})
	if err != nil {
		t.Fatalf("freeze: %v", err)
	}
	if frozen.Membership.Status != MembershipFrozen || frozen.Status != MemberInactive {
		t.Fatalf("expected frozen/inactive, got %s/%s", frozen.Membership.Status, frozen.Status)
	}
	wantExpiry := now.AddDate(0, 0, 24) // original 10 + 14
	if !frozen.Membership.ExpiresOn.Equal(wantExpiry) {
		t.Fatalf("freeze should extend expiry to %v, got %v", wantExpiry, frozen.Membership.ExpiresOn)
	}

	// unfreeze at day 4: 10 remaining frozen days should be removed again
	later := now.AddDate(0, 0, 4)
	service.now = func() time.Time { return later }
	unfrozen, err := service.UnfreezeMembership(ctx, actor, "member-a", "kembali latihan")
	if err != nil {
		t.Fatalf("unfreeze: %v", err)
	}
	if unfrozen.Membership.Status != MembershipActive || unfrozen.Status != MemberActive {
		t.Fatalf("expected active, got %s/%s", unfrozen.Membership.Status, unfrozen.Status)
	}
	if !unfrozen.Membership.ExpiresOn.Equal(now.AddDate(0, 0, 14)) {
		t.Fatalf("early unfreeze should refund unused days, got %v", unfrozen.Membership.ExpiresOn)
	}
}

func TestFreezeRequiresReasonAndValidDays(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, actor := lifecycleFixture(now)
	ctx := context.Background()
	if _, err := service.FreezeMembership(ctx, actor, "member-a", FreezeMembershipInput{Days: 14}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected invalid input without reason, got %v", err)
	}
	if _, err := service.FreezeMembership(ctx, actor, "member-a", FreezeMembershipInput{Days: 999, Reason: "x"}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected invalid input for excessive days, got %v", err)
	}
}

func TestExpiryIsDerivedWithGraceWindow(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, actor := lifecycleFixture(now)
	ctx := context.Background()

	// advance past expiry but within grace
	service.now = func() time.Time { return now.AddDate(0, 0, 13) } // expiry was +10
	member, err := service.GetMember(ctx, actor, "member-a")
	if err != nil {
		t.Fatalf("get member: %v", err)
	}
	if member.Membership.Status != MembershipExpired || !member.Membership.InGrace {
		t.Fatalf("expected expired in grace, got %s inGrace=%v", member.Membership.Status, member.Membership.InGrace)
	}
	if member.Status != MemberInactive {
		t.Fatalf("expired member should be inactive, got %s", member.Status)
	}

	// past grace window
	service.now = func() time.Time { return now.AddDate(0, 0, 30) }
	member, _ = service.GetMember(ctx, actor, "member-a")
	if member.Membership.Status != MembershipExpired || member.Membership.InGrace {
		t.Fatalf("expected expired past grace, got %s inGrace=%v", member.Membership.Status, member.Membership.InGrace)
	}
}

func TestRenewFromExpiredAndCancelReactivateFlow(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, actor := lifecycleFixture(now)
	admin := Actor{ID: "admin-a", Role: RoleSuperadmin, Authenticated: true}
	ctx := context.Background()

	// renew from active extends term
	renewed, err := service.RenewMembership(ctx, actor, "member-a", RenewMembershipInput{ExpiresOn: now.AddDate(0, 1, 0), Reason: "perpanjang bulanan"})
	if err != nil {
		t.Fatalf("renew: %v", err)
	}
	if renewed.Membership.Status != MembershipActive || !renewed.Membership.ExpiresOn.Equal(now.AddDate(0, 1, 0)) {
		t.Fatalf("unexpected renew result: %+v", renewed.Membership)
	}

	// front desk cannot cancel
	if _, err := service.CancelMembership(ctx, actor, "member-a", "pindah kota"); !errors.Is(err, ErrForbidden) {
		t.Fatalf("front desk should not cancel, got %v", err)
	}
	// admin cancels
	cancelled, err := service.CancelMembership(ctx, admin, "member-a", "pindah kota")
	if err != nil {
		t.Fatalf("cancel: %v", err)
	}
	if cancelled.Membership.Status != MembershipCancelled {
		t.Fatalf("expected cancelled, got %s", cancelled.Membership.Status)
	}
	// cannot freeze a cancelled membership
	if _, err := service.FreezeMembership(ctx, actor, "member-a", FreezeMembershipInput{Days: 7, Reason: "x"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("expected conflict freezing cancelled, got %v", err)
	}
	// reactivate
	reactivated, err := service.ReactivateMembership(ctx, admin, "member-a", ReactivateMembershipInput{ExpiresOn: now.AddDate(0, 2, 0), Reason: "kembali bergabung"})
	if err != nil {
		t.Fatalf("reactivate: %v", err)
	}
	if reactivated.Membership.Status != MembershipActive || reactivated.Status != MemberActive {
		t.Fatalf("expected active after reactivation, got %s/%s", reactivated.Membership.Status, reactivated.Status)
	}

	// audit trail recorded each transition
	events, err := service.store.ListAuditEventsBySubject(ctx, "member-a")
	if err != nil {
		t.Fatalf("list audit: %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("expected 3 audit events (renew, cancel, reactivate), got %d", len(events))
	}
}
