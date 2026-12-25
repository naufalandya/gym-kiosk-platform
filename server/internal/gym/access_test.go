package gym

import (
	"context"
	"errors"
	"testing"
	"time"
)

func accessFixture(now time.Time) (*Service, *MemoryStore) {
	store := NewMemoryStore()
	store.AddBranch(Branch{ID: "branch-a", Name: "Branch A", Status: BranchActive})
	store.AddBranch(Branch{ID: "branch-b", Name: "Branch B", Status: BranchActive})
	store.AddDevice(Device{ID: "device-a", BranchID: "branch-a", Name: "Kiosk A", TokenHash: HashDeviceToken("secret-a"), Active: true, CreatedAt: now})
	store.AddMember(Member{
		ID: "member-a", FullName: "Nadia Putri", PreferredName: "Nadia", HomeBranchID: "branch-a", Status: MemberActive,
		Membership: Membership{ID: "membership-a", PlanCode: "BASIC_1M", PlanName: "Basic 1 Bulan", Status: MembershipActive, StartsOn: now.AddDate(0, -1, 0), ExpiresOn: now.AddDate(0, 1, 0)},
	})
	store.AddMember(Member{
		ID: "member-expired", FullName: "Dimas Pratama", HomeBranchID: "branch-a", Status: MemberInactive,
		Membership: Membership{ID: "membership-expired", PlanCode: "BASIC_1M", Status: MembershipExpired, StartsOn: now.AddDate(0, -2, 0), ExpiresOn: now.AddDate(0, -1, 0)},
	})
	store.AddBiometricSubject(BiometricSubject{Reference: "subject-a", MemberID: "member-a", Active: true, CreatedAt: now})
	store.AddBiometricSubject(BiometricSubject{Reference: "subject-expired", MemberID: "member-expired", Active: true, CreatedAt: now})
	return NewService(store, func() time.Time { return now }), store
}

func TestEvaluateAccessGrantsAndIsIdempotent(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, store := accessFixture(now)
	input := AccessEvaluationInput{EventID: "event-a", DeviceID: "device-a", BranchID: "branch-a", SubjectReference: "subject-a", ScoreBand: "ACCEPTED", OccurredAt: now}

	first, err := service.EvaluateAccess(context.Background(), "secret-a", input)
	if err != nil || !first.Granted || first.VisitID == "" {
		t.Fatalf("expected granted access, decision=%+v err=%v", first, err)
	}
	second, err := service.EvaluateAccess(context.Background(), "secret-a", input)
	if err != nil || second.VisitID != first.VisitID {
		t.Fatalf("idempotent retry changed result, first=%+v second=%+v err=%v", first, second, err)
	}
	visits, _ := store.ListVisits(context.Background(), "branch-a", "", 10)
	if len(visits) != 1 {
		t.Fatalf("expected one visit, got %d", len(visits))
	}
}

func TestEvaluateAccessAppliesAntiPassback(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, _ := accessFixture(now)
	base := AccessEvaluationInput{DeviceID: "device-a", BranchID: "branch-a", SubjectReference: "subject-a", ScoreBand: "ACCEPTED", OccurredAt: now}
	base.EventID = "event-first"
	if decision, err := service.EvaluateAccess(context.Background(), "secret-a", base); err != nil || !decision.Granted {
		t.Fatalf("first access should pass: %+v %v", decision, err)
	}
	base.EventID = "event-second"
	base.OccurredAt = now.Add(time.Minute)
	decision, err := service.EvaluateAccess(context.Background(), "secret-a", base)
	if err != nil || decision.Granted || decision.DecisionCode != "ANTI_PASSBACK" {
		t.Fatalf("expected anti-passback denial, decision=%+v err=%v", decision, err)
	}
}

func TestEvaluateAccessDeniesExpiredMember(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, _ := accessFixture(now)
	decision, err := service.EvaluateAccess(context.Background(), "secret-a", AccessEvaluationInput{EventID: "expired-event", DeviceID: "device-a", BranchID: "branch-a", SubjectReference: "subject-expired", ScoreBand: "ACCEPTED", OccurredAt: now})
	if err != nil || decision.Granted || decision.DecisionCode != "MEMBERSHIP_INACTIVE" {
		t.Fatalf("expected inactive denial, decision=%+v err=%v", decision, err)
	}
}

func TestEvaluateAccessRejectsWrongDeviceCredential(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, _ := accessFixture(now)
	_, err := service.EvaluateAccess(context.Background(), "wrong", AccessEvaluationInput{EventID: "wrong-token", DeviceID: "device-a", BranchID: "branch-a", SubjectReference: "subject-a", ScoreBand: "ACCEPTED", OccurredAt: now})
	if !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("expected unauthenticated, got %v", err)
	}
}

func TestEvaluateAccessDoesNotRevealIdempotentResultToWrongCredential(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, _ := accessFixture(now)
	input := AccessEvaluationInput{EventID: "private-retry", DeviceID: "device-a", BranchID: "branch-a", SubjectReference: "subject-a", ScoreBand: "ACCEPTED", OccurredAt: now}
	if decision, err := service.EvaluateAccess(context.Background(), "secret-a", input); err != nil || !decision.Granted {
		t.Fatalf("fixture access should pass: %+v %v", decision, err)
	}
	if _, err := service.EvaluateAccess(context.Background(), "wrong", input); !errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("idempotent result leaked to wrong credential: %v", err)
	}
}

func TestBiometricEnrollmentRequiresCurrentConsent(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, _ := accessFixture(now)
	ctx := context.Background()
	actor := Actor{ID: "fd-a", Role: RoleFrontDesk, BranchScope: []string{"branch-a"}, Authenticated: true}
	if err := service.EnsureDefaultDocuments(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := service.EnrollBiometricSubject(ctx, actor, "member-a", EnrollBiometricInput{SubjectReference: "new-subject"}); !errors.Is(err, ErrConflict) {
		t.Fatalf("enrollment without consent should conflict, got %v", err)
	}
	if _, err := service.RecordConsent(ctx, actor, "member-a", RecordConsentInput{DocumentCode: "biometric-consent", Method: "in_person_assisted"}); err != nil {
		t.Fatalf("record consent: %v", err)
	}
	if subject, err := service.EnrollBiometricSubject(ctx, actor, "member-a", EnrollBiometricInput{SubjectReference: "new-subject"}); err != nil || !subject.Active {
		t.Fatalf("expected enrollment after consent, subject=%+v err=%v", subject, err)
	}
}

func TestFallbackCodeIsSingleUse(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, _ := accessFixture(now)
	actor := Actor{ID: "fd-a", Role: RoleFrontDesk, BranchScope: []string{"branch-a"}, Authenticated: true}
	issued, err := service.IssueAccessCode(context.Background(), actor, "member-a", "branch-a")
	if err != nil {
		t.Fatalf("issue code: %v", err)
	}
	input := FallbackAccessInput{EventID: "fallback-a", DeviceID: "device-a", BranchID: "branch-a", Code: issued.PlainCode, OccurredAt: now}
	decision, err := service.EvaluateFallbackAccess(context.Background(), "secret-a", input)
	if err != nil || !decision.Granted {
		t.Fatalf("fallback should grant, decision=%+v err=%v", decision, err)
	}
	input.EventID = "fallback-reuse"
	decision, err = service.EvaluateFallbackAccess(context.Background(), "secret-a", input)
	if err != nil || decision.Granted || decision.DecisionCode != "FALLBACK_INVALID" {
		t.Fatalf("reused code should deny, decision=%+v err=%v", decision, err)
	}
}

func TestOfflineEntitlementAndVisitCorrection(t *testing.T) {
	now := time.Date(2026, 9, 15, 8, 0, 0, 0, time.UTC)
	service, _ := accessFixture(now)
	items, err := service.OfflineEntitlements(context.Background(), "secret-a", "device-a", "branch-a")
	if err != nil || len(items) != 1 || items[0].SubjectReference != "subject-a" {
		t.Fatalf("unexpected offline entitlements: %+v err=%v", items, err)
	}
	decision, err := service.EvaluateAccess(context.Background(), "secret-a", AccessEvaluationInput{EventID: "correct-me", DeviceID: "device-a", BranchID: "branch-a", SubjectReference: "subject-a", ScoreBand: "ACCEPTED", OccurredAt: now})
	if err != nil || !decision.Granted {
		t.Fatalf("create visit: %+v %v", decision, err)
	}
	admin := Actor{ID: "admin-a", Role: RoleBranchAdmin, BranchScope: []string{"branch-a"}, Authenticated: true}
	visit, err := service.CorrectVisit(context.Background(), admin, decision.VisitID, "Pemindaian uji coba")
	if err != nil || visit.Status != "VOIDED" || visit.CorrectedAt == nil {
		t.Fatalf("expected voided visit, visit=%+v err=%v", visit, err)
	}
}
