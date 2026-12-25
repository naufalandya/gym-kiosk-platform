package gym

import (
	"context"
	"errors"
	"testing"
	"time"
)

func dqFixture(now time.Time) (*Service, Actor, Actor) {
	store := NewMemoryStore()
	store.AddBranch(Branch{ID: "branch-a", Name: "Branch A", Status: BranchActive})
	// active, no email, expiring in 3 days
	store.AddMember(Member{ID: "m1", HomeBranchID: "branch-a", FullName: "No Email", Phone: "08", Status: MemberActive, RegisteredAt: now.AddDate(0, -2, 0),
		Membership: Membership{ID: "ms1", Status: MembershipActive, StartsOn: now.AddDate(0, -1, 0), ExpiresOn: now.AddDate(0, 0, 3)}})
	// pending cash, registered 5 days ago (stale)
	store.AddMember(Member{ID: "m2", HomeBranchID: "branch-a", FullName: "Stale Pending", Phone: "09", Email: "s@x.test", Status: MemberRegistered, RegisteredAt: now.AddDate(0, 0, -5),
		Membership: Membership{ID: "ms2", Status: MembershipPendingCash, StartsOn: now, ExpiresOn: now.AddDate(0, 1, 0)}})
	service := NewService(store, func() time.Time { return now })
	admin := Actor{ID: "admin-1", Role: RoleSuperadmin, Authenticated: true}
	frontDesk := Actor{ID: "fd-1", Role: RoleFrontDesk, BranchScope: []string{"branch-a"}, Authenticated: true}
	return service, admin, frontDesk
}

func TestDataQualityReport(t *testing.T) {
	now := time.Date(2026, 9, 16, 8, 0, 0, 0, time.UTC)
	service, admin, frontDesk := dqFixture(now)
	ctx := context.Background()

	if _, err := service.DataQuality(ctx, frontDesk, ""); !errors.Is(err, ErrForbidden) {
		t.Fatalf("front desk must not access data quality, got %v", err)
	}
	report, err := service.DataQuality(ctx, admin, "")
	if err != nil {
		t.Fatalf("data quality: %v", err)
	}
	if report.Members != 2 {
		t.Fatalf("expected 2 members scanned, got %d", report.Members)
	}
	counts := map[string]int{}
	for _, issue := range report.Issues {
		counts[issue.Code] = issue.Count
	}
	if counts["no-email"] != 1 {
		t.Fatalf("expected 1 no-email, got %d", counts["no-email"])
	}
	if counts["expiring-soon"] != 1 {
		t.Fatalf("expected 1 expiring-soon, got %d", counts["expiring-soon"])
	}
	if counts["pending-cash-stale"] != 1 {
		t.Fatalf("expected 1 pending-cash-stale, got %d", counts["pending-cash-stale"])
	}
}

func TestExportDataset(t *testing.T) {
	now := time.Date(2026, 9, 16, 8, 0, 0, 0, time.UTC)
	service, admin, frontDesk := dqFixture(now)
	ctx := context.Background()

	if _, _, err := service.ExportDataset(ctx, frontDesk, "members", ""); !errors.Is(err, ErrForbidden) {
		t.Fatalf("front desk must not export, got %v", err)
	}
	header, rows, err := service.ExportDataset(ctx, admin, "members", "")
	if err != nil || len(header) == 0 || len(rows) != 2 {
		t.Fatalf("expected 2 member rows, got %d header=%d err=%v", len(rows), len(header), err)
	}
	if _, _, err := service.ExportDataset(ctx, admin, "ghost", ""); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("unknown dataset should be invalid, got %v", err)
	}
}
