package gym

import (
	"context"
	"errors"
	"testing"
	"time"
)

func classFixture(now time.Time) (*Service, Actor) {
	store := NewMemoryStore()
	store.AddBranch(Branch{ID: "branch-a", Name: "Branch A", Status: BranchActive})
	for _, id := range []string{"member-a", "member-b", "member-c"} {
		store.AddMember(Member{ID: id, HomeBranchID: "branch-a", FullName: "Member " + id, Status: MemberActive,
			Membership: Membership{ID: "m-" + id, Status: MembershipActive, StartsOn: now.AddDate(0, -1, 0), ExpiresOn: now.AddDate(0, 1, 0)}})
	}
	service := NewService(store, func() time.Time { return now })
	frontDesk := Actor{ID: "fd-1", Role: RoleFrontDesk, BranchScope: []string{"branch-a"}, Authenticated: true}
	return service, frontDesk
}

func TestClassCapacityWaitlistAndPromotion(t *testing.T) {
	now := time.Date(2026, 9, 16, 6, 0, 0, 0, time.UTC)
	service, fd := classFixture(now)
	ctx := context.Background()

	class, err := service.CreateClass(ctx, fd, "", CreateClassInput{Title: "Yoga", BranchID: "branch-a", Capacity: 1, StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)})
	if err != nil {
		t.Fatalf("create class: %v", err)
	}

	a, err := service.BookClass(ctx, fd, class.ID, "member-a")
	if err != nil || a.Status != BookingBooked {
		t.Fatalf("first booking should be BOOKED: %+v err=%v", a, err)
	}
	b, err := service.BookClass(ctx, fd, class.ID, "member-b")
	if err != nil || b.Status != BookingWaitlisted || b.Position != 1 {
		t.Fatalf("second booking should be WAITLISTED pos 1: %+v err=%v", b, err)
	}
	// duplicate active booking rejected
	if _, err := service.BookClass(ctx, fd, class.ID, "member-a"); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate booking should conflict, got %v", err)
	}

	// roster counts
	_, bookings, err := service.ClassRoster(ctx, fd, class.ID)
	if err != nil || len(bookings) != 2 {
		t.Fatalf("expected 2 bookings, got %d err=%v", len(bookings), err)
	}

	// cancel A -> B promoted to BOOKED
	promoted, didPromote, err := service.CancelBooking(ctx, fd, a.ID)
	if err != nil || !didPromote || promoted.MemberID != "member-b" || promoted.Status != BookingBooked {
		t.Fatalf("cancel should promote member-b: promoted=%+v promote=%v err=%v", promoted, didPromote, err)
	}

	// mark B attended
	attended, err := service.MarkBookingAttendance(ctx, fd, promoted.ID, BookingAttended)
	if err != nil || attended.Status != BookingAttended {
		t.Fatalf("mark attended: %+v err=%v", attended, err)
	}
}

func TestBookingCancelledClassRejected(t *testing.T) {
	now := time.Date(2026, 9, 16, 6, 0, 0, 0, time.UTC)
	service, fd := classFixture(now)
	ctx := context.Background()
	class, _ := service.CreateClass(ctx, fd, "", CreateClassInput{Title: "HIIT", BranchID: "branch-a", Capacity: 10, StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)})
	cancelled := ClassCancelled
	if _, err := service.UpdateClass(ctx, fd, class.ID, UpdateClassInput{Status: &cancelled}); err != nil {
		t.Fatalf("cancel class: %v", err)
	}
	if _, err := service.BookClass(ctx, fd, class.ID, "member-a"); !errors.Is(err, ErrConflict) {
		t.Fatalf("booking a cancelled class should conflict, got %v", err)
	}
}

func TestClassScopeEnforced(t *testing.T) {
	now := time.Date(2026, 9, 16, 6, 0, 0, 0, time.UTC)
	service, _ := classFixture(now)
	ctx := context.Background()
	trainer := Actor{ID: "tr-1", Role: RoleTrainer, BranchScope: []string{"branch-a"}, Authenticated: true}
	if _, err := service.CreateClass(ctx, trainer, "", CreateClassInput{Title: "X", BranchID: "branch-a", Capacity: 5, StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour)}); !errors.Is(err, ErrForbidden) {
		t.Fatalf("trainer must not create class, got %v", err)
	}
}
