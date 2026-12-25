package gym

import (
	"context"
	"strings"
	"time"
)

func canManageClass(actor Actor) bool {
	switch actor.Role {
	case RoleSuperadmin, RoleAreaManager, RoleBranchAdmin, RoleFrontDesk:
		return true
	}
	return false
}

func classCounts(bookings []ClassBooking) (booked, waitlist int) {
	for _, b := range bookings {
		switch b.Status {
		case BookingBooked:
			booked++
		case BookingWaitlisted:
			waitlist++
		}
	}
	return booked, waitlist
}

func (s *Service) ListClasses(ctx context.Context, actor Actor, branchID string, from, to time.Time) ([]GymClass, error) {
	if !actor.Authenticated {
		return nil, ErrUnauthenticated
	}
	if branchID != "" && !canAccessBranch(actor, branchID) {
		return nil, ErrForbidden
	}
	classes, err := s.store.ListClasses(ctx, branchID, from, to)
	if err != nil {
		return nil, err
	}
	result := make([]GymClass, 0, len(classes))
	for _, class := range classes {
		if actor.Role != RoleSuperadmin && branchID == "" && !canAccessBranch(actor, class.BranchID) {
			continue
		}
		bookings, err := s.store.ListBookingsByClass(ctx, class.ID)
		if err != nil {
			return nil, err
		}
		class.BookedCount, class.WaitlistCount = classCounts(bookings)
		result = append(result, class)
	}
	return result, nil
}

// ClassRoster returns a class with its bookings (booked then waitlisted).
func (s *Service) ClassRoster(ctx context.Context, actor Actor, classID string) (GymClass, []ClassBooking, error) {
	if !actor.Authenticated {
		return GymClass{}, nil, ErrUnauthenticated
	}
	class, err := s.store.GetClass(ctx, classID)
	if err != nil {
		return GymClass{}, nil, err
	}
	if !canAccessBranch(actor, class.BranchID) {
		return GymClass{}, nil, ErrForbidden
	}
	bookings, err := s.store.ListBookingsByClass(ctx, classID)
	if err != nil {
		return GymClass{}, nil, err
	}
	class.BookedCount, class.WaitlistCount = classCounts(bookings)
	return class, bookings, nil
}

func (s *Service) CreateClass(ctx context.Context, actor Actor, trainerName string, input CreateClassInput) (GymClass, error) {
	if !actor.Authenticated {
		return GymClass{}, ErrUnauthenticated
	}
	if !canManageClass(actor) {
		return GymClass{}, ErrForbidden
	}
	if !canAccessBranch(actor, input.BranchID) {
		return GymClass{}, ErrForbidden
	}
	if strings.TrimSpace(input.Title) == "" || input.Capacity <= 0 || input.StartsAt.IsZero() || !input.EndsAt.After(input.StartsAt) {
		return GymClass{}, ErrInvalidInput
	}
	if _, err := s.store.GetBranch(ctx, input.BranchID); err != nil {
		return GymClass{}, err
	}
	now := s.now().UTC()
	class := GymClass{
		ID:          newID("class"),
		Title:       strings.TrimSpace(input.Title),
		BranchID:    input.BranchID,
		TrainerID:   strings.TrimSpace(input.TrainerID),
		TrainerName: strings.TrimSpace(trainerName),
		Capacity:    input.Capacity,
		StartsAt:    input.StartsAt.UTC(),
		EndsAt:      input.EndsAt.UTC(),
		Status:      ClassScheduled,
		Notes:       strings.TrimSpace(input.Notes),
		CreatedBy:   actor.ID,
		CreatedAt:   now,
	}
	if err := s.store.CreateClass(ctx, class); err != nil {
		return GymClass{}, err
	}
	return class, nil
}

func (s *Service) UpdateClass(ctx context.Context, actor Actor, id string, input UpdateClassInput) (GymClass, error) {
	if !actor.Authenticated {
		return GymClass{}, ErrUnauthenticated
	}
	if !canManageClass(actor) {
		return GymClass{}, ErrForbidden
	}
	class, err := s.store.GetClass(ctx, id)
	if err != nil {
		return GymClass{}, err
	}
	if !canAccessBranch(actor, class.BranchID) {
		return GymClass{}, ErrForbidden
	}
	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		if title == "" {
			return GymClass{}, ErrInvalidInput
		}
		class.Title = title
	}
	if input.Capacity != nil {
		if *input.Capacity <= 0 {
			return GymClass{}, ErrInvalidInput
		}
		class.Capacity = *input.Capacity
	}
	if input.StartsAt != nil {
		class.StartsAt = input.StartsAt.UTC()
	}
	if input.EndsAt != nil {
		class.EndsAt = input.EndsAt.UTC()
	}
	if input.Notes != nil {
		class.Notes = strings.TrimSpace(*input.Notes)
	}
	if input.Status != nil {
		if *input.Status != ClassScheduled && *input.Status != ClassCancelled {
			return GymClass{}, ErrInvalidInput
		}
		class.Status = *input.Status
	}
	if !class.EndsAt.After(class.StartsAt) {
		return GymClass{}, ErrInvalidInput
	}
	if err := s.store.UpdateClass(ctx, class); err != nil {
		return GymClass{}, err
	}
	return class, nil
}

// BookClass books a member into a class, resolving to BOOKED or WAITLISTED based
// on capacity.
func (s *Service) BookClass(ctx context.Context, actor Actor, classID, memberID string) (ClassBooking, error) {
	if !actor.Authenticated {
		return ClassBooking{}, ErrUnauthenticated
	}
	if !canManageClass(actor) {
		return ClassBooking{}, ErrForbidden
	}
	class, err := s.store.GetClass(ctx, classID)
	if err != nil {
		return ClassBooking{}, err
	}
	if !canAccessBranch(actor, class.BranchID) {
		return ClassBooking{}, ErrForbidden
	}
	if class.Status != ClassScheduled {
		return ClassBooking{}, ErrConflict
	}
	member, err := s.store.GetMember(ctx, memberID)
	if err != nil {
		return ClassBooking{}, err
	}
	if !canAccessBranch(actor, member.HomeBranchID) {
		return ClassBooking{}, ErrForbidden
	}
	booking := ClassBooking{
		ID:         newID("booking"),
		ClassID:    class.ID,
		MemberID:   member.ID,
		MemberName: member.FullName,
		BookedAt:   s.now().UTC(),
		DecidedBy:  actor.ID,
	}
	return s.store.BookClass(ctx, booking, class.Capacity)
}

// CancelBooking cancels a booking and promotes the earliest waitlisted member if
// a booked slot was freed. Returns the promoted booking when one occurred.
func (s *Service) CancelBooking(ctx context.Context, actor Actor, bookingID string) (ClassBooking, bool, error) {
	if !actor.Authenticated {
		return ClassBooking{}, false, ErrUnauthenticated
	}
	if !canManageClass(actor) {
		return ClassBooking{}, false, ErrForbidden
	}
	booking, err := s.store.GetBooking(ctx, bookingID)
	if err != nil {
		return ClassBooking{}, false, err
	}
	class, err := s.store.GetClass(ctx, booking.ClassID)
	if err != nil {
		return ClassBooking{}, false, err
	}
	if !canAccessBranch(actor, class.BranchID) {
		return ClassBooking{}, false, ErrForbidden
	}
	return s.store.CancelBooking(ctx, bookingID)
}

func (s *Service) MarkBookingAttendance(ctx context.Context, actor Actor, bookingID string, status BookingStatus) (ClassBooking, error) {
	if !actor.Authenticated {
		return ClassBooking{}, ErrUnauthenticated
	}
	booking, err := s.store.GetBooking(ctx, bookingID)
	if err != nil {
		return ClassBooking{}, err
	}
	class, err := s.store.GetClass(ctx, booking.ClassID)
	if err != nil {
		return ClassBooking{}, err
	}
	if !canAccessBranch(actor, class.BranchID) {
		return ClassBooking{}, ErrForbidden
	}
	ownTrainer := actor.Role == RoleTrainer && class.TrainerID == actor.ID
	if !canManageClass(actor) && !ownTrainer {
		return ClassBooking{}, ErrForbidden
	}
	if status != BookingAttended && status != BookingNoShow {
		return ClassBooking{}, ErrInvalidInput
	}
	if booking.Status != BookingBooked && booking.Status != BookingAttended && booking.Status != BookingNoShow {
		return ClassBooking{}, ErrConflict
	}
	booking.Status = status
	if err := s.store.UpdateBooking(ctx, booking); err != nil {
		return ClassBooking{}, err
	}
	return booking, nil
}
