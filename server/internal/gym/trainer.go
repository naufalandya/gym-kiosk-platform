package gym

import (
	"context"
	"strings"
	"time"
)

func canManagePT(actor Actor) bool {
	switch actor.Role {
	case RoleSuperadmin, RoleAreaManager, RoleBranchAdmin, RoleFrontDesk:
		return true
	}
	return false
}

// --- PT packages (catalog) ---

func (s *Service) ListPTPackages(ctx context.Context, actor Actor) ([]PTPackage, error) {
	if !actor.Authenticated {
		return nil, ErrUnauthenticated
	}
	return s.store.ListPTPackages(ctx)
}

func (s *Service) CreatePTPackage(ctx context.Context, actor Actor, input CreatePTPackageInput) (PTPackage, error) {
	if !actor.Authenticated {
		return PTPackage{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin {
		return PTPackage{}, ErrForbidden
	}
	code := strings.ToUpper(strings.TrimSpace(input.Code))
	if code == "" || strings.TrimSpace(input.Name) == "" || input.Sessions <= 0 || input.PriceIDR < 0 {
		return PTPackage{}, ErrInvalidInput
	}
	if _, err := s.store.GetPTPackage(ctx, code); err == nil {
		return PTPackage{}, ErrConflict
	}
	pkg := PTPackage{Code: code, Name: strings.TrimSpace(input.Name), Sessions: input.Sessions, PriceIDR: input.PriceIDR, Active: true}
	if err := s.store.SavePTPackage(ctx, pkg); err != nil {
		return PTPackage{}, err
	}
	return pkg, nil
}

func (s *Service) UpdatePTPackage(ctx context.Context, actor Actor, code string, input UpdatePTPackageInput) (PTPackage, error) {
	if !actor.Authenticated {
		return PTPackage{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin {
		return PTPackage{}, ErrForbidden
	}
	pkg, err := s.store.GetPTPackage(ctx, code)
	if err != nil {
		return PTPackage{}, err
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return PTPackage{}, ErrInvalidInput
		}
		pkg.Name = name
	}
	if input.Sessions != nil {
		if *input.Sessions <= 0 {
			return PTPackage{}, ErrInvalidInput
		}
		pkg.Sessions = *input.Sessions
	}
	if input.PriceIDR != nil {
		if *input.PriceIDR < 0 {
			return PTPackage{}, ErrInvalidInput
		}
		pkg.PriceIDR = *input.PriceIDR
	}
	if input.Active != nil {
		pkg.Active = *input.Active
	}
	if err := s.store.SavePTPackage(ctx, pkg); err != nil {
		return PTPackage{}, err
	}
	return pkg, nil
}

// EnsureDefaultPTPackages seeds the initial PT catalog when it is empty.
func (s *Service) EnsureDefaultPTPackages(ctx context.Context) error {
	existing, err := s.store.ListPTPackages(ctx)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}
	for _, pkg := range DefaultPTPackages() {
		if err := s.store.SavePTPackage(ctx, pkg); err != nil {
			return err
		}
	}
	return nil
}

// --- PT sessions ---

func (s *Service) ListPTSessions(ctx context.Context, actor Actor, branchID, trainerID string, from, to time.Time) ([]PTSession, error) {
	if !actor.Authenticated {
		return nil, ErrUnauthenticated
	}
	if branchID != "" && !canAccessBranch(actor, branchID) {
		return nil, ErrForbidden
	}
	sessions, err := s.store.ListPTSessions(ctx, branchID, trainerID, from, to)
	if err != nil {
		return nil, err
	}
	if actor.Role == RoleSuperadmin || branchID != "" {
		return sessions, nil
	}
	filtered := make([]PTSession, 0, len(sessions))
	for _, session := range sessions {
		if canAccessBranch(actor, session.BranchID) {
			filtered = append(filtered, session)
		}
	}
	return filtered, nil
}

// CreatePTSession books a session. trainerName is resolved by the caller from
// the identity store; member and package are resolved here from the domain store.
func (s *Service) CreatePTSession(ctx context.Context, actor Actor, trainerName string, input CreatePTSessionInput) (PTSession, error) {
	if !actor.Authenticated {
		return PTSession{}, ErrUnauthenticated
	}
	if !canManagePT(actor) {
		return PTSession{}, ErrForbidden
	}
	if !canAccessBranch(actor, input.BranchID) {
		return PTSession{}, ErrForbidden
	}
	if strings.TrimSpace(input.TrainerID) == "" || strings.TrimSpace(trainerName) == "" ||
		input.StartsAt.IsZero() || !input.EndsAt.After(input.StartsAt) {
		return PTSession{}, ErrInvalidInput
	}
	member, err := s.store.GetMember(ctx, input.MemberID)
	if err != nil {
		return PTSession{}, err
	}
	if !canAccessBranch(actor, member.HomeBranchID) {
		return PTSession{}, ErrForbidden
	}
	if _, err := s.store.GetBranch(ctx, input.BranchID); err != nil {
		return PTSession{}, err
	}
	packageName := ""
	if code := strings.TrimSpace(input.PackageCode); code != "" {
		pkg, err := s.store.GetPTPackage(ctx, code)
		if err != nil || !pkg.Active {
			return PTSession{}, ErrInvalidInput
		}
		packageName = pkg.Name
	}
	now := s.now().UTC()
	session := PTSession{
		ID:          newID("pt"),
		MemberID:    member.ID,
		MemberName:  member.FullName,
		TrainerID:   input.TrainerID,
		TrainerName: strings.TrimSpace(trainerName),
		BranchID:    input.BranchID,
		PackageCode: strings.TrimSpace(input.PackageCode),
		PackageName: packageName,
		StartsAt:    input.StartsAt.UTC(),
		EndsAt:      input.EndsAt.UTC(),
		Status:      PTScheduled,
		Notes:       strings.TrimSpace(input.Notes),
		CreatedBy:   actor.ID,
		CreatedAt:   now,
	}
	if err := s.store.CreatePTSession(ctx, session); err != nil {
		return PTSession{}, err
	}
	return session, nil
}

func (s *Service) UpdatePTSession(ctx context.Context, actor Actor, id string, input UpdatePTSessionInput) (PTSession, error) {
	if !actor.Authenticated {
		return PTSession{}, ErrUnauthenticated
	}
	session, err := s.store.GetPTSession(ctx, id)
	if err != nil {
		return PTSession{}, err
	}
	if !canAccessBranch(actor, session.BranchID) {
		return PTSession{}, ErrForbidden
	}
	ownTrainer := actor.Role == RoleTrainer && session.TrainerID == actor.ID
	if !canManagePT(actor) && !ownTrainer {
		return PTSession{}, ErrForbidden
	}
	// Rescheduling is limited to managers; trainers may only update status/notes.
	if input.StartsAt != nil || input.EndsAt != nil {
		if !canManagePT(actor) {
			return PTSession{}, ErrForbidden
		}
		if input.StartsAt != nil {
			session.StartsAt = input.StartsAt.UTC()
		}
		if input.EndsAt != nil {
			session.EndsAt = input.EndsAt.UTC()
		}
	}
	if input.Status != nil {
		switch *input.Status {
		case PTScheduled, PTCompleted, PTCancelled, PTNoShow:
			session.Status = *input.Status
		default:
			return PTSession{}, ErrInvalidInput
		}
	}
	if input.Notes != nil {
		session.Notes = strings.TrimSpace(*input.Notes)
	}
	if !session.EndsAt.After(session.StartsAt) {
		return PTSession{}, ErrInvalidInput
	}
	if err := s.store.UpdatePTSession(ctx, session); err != nil {
		return PTSession{}, err
	}
	return session, nil
}
