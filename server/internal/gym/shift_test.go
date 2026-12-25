package gym

import (
	"context"
	"errors"
	"testing"
	"time"
)

func shiftFixture(now time.Time) (*Service, Actor, Actor, Actor) {
	store := NewMemoryStore()
	store.AddBranch(Branch{ID: "branch-a", Name: "Branch A", Status: BranchActive})
	store.AddBranch(Branch{ID: "branch-b", Name: "Branch B", Status: BranchActive})
	service := NewService(store, func() time.Time { return now })
	admin := Actor{ID: "admin-1", Role: RoleSuperadmin, Authenticated: true}
	branchAdmin := Actor{ID: "ba-1", Role: RoleBranchAdmin, BranchScope: []string{"branch-a"}, Authenticated: true}
	frontDesk := Actor{ID: "fd-1", Role: RoleFrontDesk, BranchScope: []string{"branch-a"}, Authenticated: true}
	return service, admin, branchAdmin, frontDesk
}

func TestShiftLifecycle(t *testing.T) {
	now := time.Date(2026, 9, 16, 6, 0, 0, 0, time.UTC)
	service, _, branchAdmin, frontDesk := shiftFixture(now)
	ctx := context.Background()
	start := now.Add(2 * time.Hour)
	end := now.Add(10 * time.Hour)

	// front desk cannot create
	if _, err := service.CreateShift(ctx, frontDesk, "Ayu", CreateShiftInput{StaffID: "fd-1", BranchID: "branch-a", StartsAt: start, EndsAt: end}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("front desk must not create shift, got %v", err)
	}
	// branch admin cannot schedule outside scope
	if _, err := service.CreateShift(ctx, branchAdmin, "Ayu", CreateShiftInput{StaffID: "fd-1", BranchID: "branch-b", StartsAt: start, EndsAt: end}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("out-of-scope branch must be forbidden, got %v", err)
	}
	// invalid time range
	if _, err := service.CreateShift(ctx, branchAdmin, "Ayu", CreateShiftInput{StaffID: "fd-1", BranchID: "branch-a", StartsAt: end, EndsAt: start}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("invalid time range must be rejected, got %v", err)
	}

	shift, err := service.CreateShift(ctx, branchAdmin, "Ayu Front Desk", CreateShiftInput{StaffID: "fd-1", BranchID: "branch-a", Role: "Front desk", StartsAt: start, EndsAt: end, Notes: "shift pagi"})
	if err != nil {
		t.Fatalf("create shift: %v", err)
	}
	if shift.Status != ShiftScheduled || shift.StaffName != "Ayu Front Desk" {
		t.Fatalf("unexpected shift: %+v", shift)
	}

	// list within window, scoped
	shifts, err := service.ListShifts(ctx, branchAdmin, "", now, now.Add(24*time.Hour))
	if err != nil || len(shifts) != 1 {
		t.Fatalf("expected 1 shift, got %d err=%v", len(shifts), err)
	}
	// window excluding the shift returns none
	empty, _ := service.ListShifts(ctx, branchAdmin, "", now.Add(48*time.Hour), now.Add(72*time.Hour))
	if len(empty) != 0 {
		t.Fatalf("expected no shifts outside window, got %d", len(empty))
	}

	// cancel via update
	cancelled := ShiftCancelled
	updated, err := service.UpdateShift(ctx, branchAdmin, shift.ID, UpdateShiftInput{Status: &cancelled})
	if err != nil || updated.Status != ShiftCancelled {
		t.Fatalf("cancel shift: %+v err=%v", updated, err)
	}
}
