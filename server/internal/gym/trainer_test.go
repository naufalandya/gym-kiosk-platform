package gym

import (
	"context"
	"errors"
	"testing"
	"time"
)

func ptFixture(now time.Time) (*Service, *MemoryStore, Actor, Actor) {
	store := NewMemoryStore()
	store.AddBranch(Branch{ID: "branch-a", Name: "Branch A", Status: BranchActive})
	store.AddMember(Member{ID: "member-a", HomeBranchID: "branch-a", FullName: "Nadia", Status: MemberActive,
		Membership: Membership{ID: "m-a", Status: MembershipActive, StartsOn: now.AddDate(0, -1, 0), ExpiresOn: now.AddDate(0, 1, 0)}})
	service := NewService(store, func() time.Time { return now })
	admin := Actor{ID: "admin-1", Role: RoleSuperadmin, Authenticated: true}
	frontDesk := Actor{ID: "fd-1", Role: RoleFrontDesk, BranchScope: []string{"branch-a"}, Authenticated: true}
	return service, store, admin, frontDesk
}

func TestPTPackageCatalog(t *testing.T) {
	now := time.Date(2026, 9, 16, 6, 0, 0, 0, time.UTC)
	service, _, admin, frontDesk := ptFixture(now)
	ctx := context.Background()

	if err := service.EnsureDefaultPTPackages(ctx); err != nil {
		t.Fatalf("seed pt packages: %v", err)
	}
	pkgs, err := service.ListPTPackages(ctx, frontDesk)
	if err != nil || len(pkgs) != 3 {
		t.Fatalf("expected 3 pt packages, got %d err=%v", len(pkgs), err)
	}
	if _, err := service.CreatePTPackage(ctx, frontDesk, CreatePTPackageInput{Code: "X", Name: "X", Sessions: 3}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("front desk must not create pt package, got %v", err)
	}
	if _, err := service.CreatePTPackage(ctx, admin, CreatePTPackageInput{Code: "PT_5", Name: "dup", Sessions: 5}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate pt package should conflict, got %v", err)
	}
	if _, err := service.CreatePTPackage(ctx, admin, CreatePTPackageInput{Code: "PT_1", Name: "Trial", Sessions: 0}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("zero sessions should be invalid, got %v", err)
	}
}

func TestPTSessionLifecycle(t *testing.T) {
	now := time.Date(2026, 9, 16, 6, 0, 0, 0, time.UTC)
	service, _, _, frontDesk := ptFixture(now)
	ctx := context.Background()
	_ = service.EnsureDefaultPTPackages(ctx)
	start := now.Add(2 * time.Hour)
	end := now.Add(3 * time.Hour)

	// unknown member -> not found
	if _, err := service.CreatePTSession(ctx, frontDesk, "Coach Budi", CreatePTSessionInput{MemberID: "ghost", TrainerID: "tr-1", BranchID: "branch-a", StartsAt: start, EndsAt: end}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("unknown member should be not found, got %v", err)
	}
	// invalid time range
	if _, err := service.CreatePTSession(ctx, frontDesk, "Coach Budi", CreatePTSessionInput{MemberID: "member-a", TrainerID: "tr-1", BranchID: "branch-a", StartsAt: end, EndsAt: start}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid time range should be rejected, got %v", err)
	}

	session, err := service.CreatePTSession(ctx, frontDesk, "Coach Budi", CreatePTSessionInput{MemberID: "member-a", TrainerID: "tr-1", BranchID: "branch-a", PackageCode: "PT_5", StartsAt: start, EndsAt: end, Notes: "sesi awal"})
	if err != nil {
		t.Fatalf("create pt session: %v", err)
	}
	if session.Status != PTScheduled || session.MemberName != "Nadia" || session.PackageName != "PT 5 Sesi" {
		t.Fatalf("unexpected session: %+v", session)
	}

	// trainer (owner) can complete
	trainer := Actor{ID: "tr-1", Role: RoleTrainer, BranchScope: []string{"branch-a"}, Authenticated: true}
	done := PTCompleted
	updated, err := service.UpdatePTSession(ctx, trainer, session.ID, UpdatePTSessionInput{Status: &done})
	if err != nil || updated.Status != PTCompleted {
		t.Fatalf("trainer complete own session: %+v err=%v", updated, err)
	}
	// trainer cannot reschedule
	newStart := now.Add(5 * time.Hour)
	if _, err := service.UpdatePTSession(ctx, trainer, session.ID, UpdatePTSessionInput{StartsAt: &newStart}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("trainer must not reschedule, got %v", err)
	}
	// other trainer cannot touch
	other := Actor{ID: "tr-2", Role: RoleTrainer, BranchScope: []string{"branch-a"}, Authenticated: true}
	if _, err := service.UpdatePTSession(ctx, other, session.ID, UpdatePTSessionInput{Status: &done}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("non-owner trainer must be forbidden, got %v", err)
	}

	sessions, err := service.ListPTSessions(ctx, frontDesk, "branch-a", "", now, now.Add(24*time.Hour))
	if err != nil || len(sessions) != 1 {
		t.Fatalf("expected 1 session, got %d err=%v", len(sessions), err)
	}
}
