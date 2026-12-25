package gym

import (
	"context"
	"strings"
	"time"
)

func canManageShift(actor Actor) bool {
	switch actor.Role {
	case RoleSuperadmin, RoleAreaManager, RoleBranchAdmin:
		return true
	}
	return false
}

// ListShifts returns shifts within an optional branch and [from,to) window,
// filtered to the actor's branch scope.
func (s *Service) ListShifts(ctx context.Context, actor Actor, branchID string, from, to time.Time) ([]Shift, error) {
	if !actor.Authenticated {
		return nil, ErrUnauthenticated
	}
	if branchID != "" && !canAccessBranch(actor, branchID) {
		return nil, ErrForbidden
	}
	shifts, err := s.store.ListShifts(ctx, branchID, from, to)
	if err != nil {
		return nil, err
	}
	if actor.Role == RoleSuperadmin || branchID != "" {
		return shifts, nil
	}
	filtered := make([]Shift, 0, len(shifts))
	for _, shift := range shifts {
		if canAccessBranch(actor, shift.BranchID) {
			filtered = append(filtered, shift)
		}
	}
	return filtered, nil
}

// CreateShift schedules a staff member. staffName is resolved by the caller from
// the identity store so this package stays decoupled from user accounts.
func (s *Service) CreateShift(ctx context.Context, actor Actor, staffName string, input CreateShiftInput) (Shift, error) {
	if !actor.Authenticated {
		return Shift{}, ErrUnauthenticated
	}
	if !canManageShift(actor) {
		return Shift{}, ErrForbidden
	}
	if !canAccessBranch(actor, input.BranchID) {
		return Shift{}, ErrForbidden
	}
	if strings.TrimSpace(input.StaffID) == "" || strings.TrimSpace(staffName) == "" ||
		input.StartsAt.IsZero() || !input.EndsAt.After(input.StartsAt) {
		return Shift{}, ErrInvalidInput
	}
	if _, err := s.store.GetBranch(ctx, input.BranchID); err != nil {
		return Shift{}, err
	}
	now := s.now().UTC()
	shift := Shift{
		ID:        newID("shift"),
		StaffID:   input.StaffID,
		StaffName: strings.TrimSpace(staffName),
		BranchID:  input.BranchID,
		Role:      strings.TrimSpace(input.Role),
		StartsAt:  input.StartsAt.UTC(),
		EndsAt:    input.EndsAt.UTC(),
		Notes:     strings.TrimSpace(input.Notes),
		Status:    ShiftScheduled,
		CreatedBy: actor.ID,
		CreatedAt: now,
	}
	if err := s.store.CreateShift(ctx, shift); err != nil {
		return Shift{}, err
	}
	return shift, nil
}

func (s *Service) UpdateShift(ctx context.Context, actor Actor, id string, input UpdateShiftInput) (Shift, error) {
	if !actor.Authenticated {
		return Shift{}, ErrUnauthenticated
	}
	if !canManageShift(actor) {
		return Shift{}, ErrForbidden
	}
	shift, err := s.store.GetShift(ctx, id)
	if err != nil {
		return Shift{}, err
	}
	if !canAccessBranch(actor, shift.BranchID) {
		return Shift{}, ErrForbidden
	}
	if input.Role != nil {
		shift.Role = strings.TrimSpace(*input.Role)
	}
	if input.StartsAt != nil {
		shift.StartsAt = input.StartsAt.UTC()
	}
	if input.EndsAt != nil {
		shift.EndsAt = input.EndsAt.UTC()
	}
	if input.Notes != nil {
		shift.Notes = strings.TrimSpace(*input.Notes)
	}
	if input.Status != nil {
		if *input.Status != ShiftScheduled && *input.Status != ShiftCancelled {
			return Shift{}, ErrInvalidInput
		}
		shift.Status = *input.Status
	}
	if !shift.EndsAt.After(shift.StartsAt) {
		return Shift{}, ErrInvalidInput
	}
	if err := s.store.UpdateShift(ctx, shift); err != nil {
		return Shift{}, err
	}
	return shift, nil
}
