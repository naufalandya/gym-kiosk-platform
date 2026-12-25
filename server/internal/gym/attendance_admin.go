package gym

import (
	"context"
	"errors"
	"strings"
	"time"
)

type EnrollBiometricInput struct {
	SubjectReference string `json:"subjectReference"`
}

type UpdateDeviceInput struct {
	Active            *bool `json:"active,omitempty"`
	MinimumAppVersion *int  `json:"minimumAppVersion,omitempty"`
}

type DeviceHeartbeatInput struct {
	DeviceID     string `json:"deviceId"`
	BranchID     string `json:"branchId"`
	AppVersion   int    `json:"appVersion"`
	ScannerState string `json:"scannerState"`
}

type IssueAccessCodeResult struct {
	Code      AccessCode `json:"accessCode"`
	PlainCode string     `json:"code"`
}

type FallbackAccessInput struct {
	EventID    string    `json:"eventId"`
	DeviceID   string    `json:"deviceId"`
	BranchID   string    `json:"branchId"`
	Code       string    `json:"code"`
	OccurredAt time.Time `json:"occurredAt"`
}

func (s *Service) ListDevices(ctx context.Context, actor Actor) ([]Device, error) {
	if !actor.Authenticated {
		return nil, ErrUnauthenticated
	}
	devices, err := s.store.ListDevices(ctx)
	if err != nil {
		return nil, err
	}
	if actor.Role == RoleSuperadmin {
		return devices, nil
	}
	result := make([]Device, 0, len(devices))
	for _, device := range devices {
		if canAccessBranch(actor, device.BranchID) {
			result = append(result, device)
		}
	}
	return result, nil
}

func (s *Service) UpdateDevice(ctx context.Context, actor Actor, deviceID string, input UpdateDeviceInput) (Device, error) {
	if !actor.Authenticated {
		return Device{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin {
		return Device{}, ErrForbidden
	}
	device, err := s.store.GetDevice(ctx, deviceID)
	if err != nil {
		return Device{}, err
	}
	if input.Active != nil {
		device.Active = *input.Active
	}
	if input.MinimumAppVersion != nil {
		if *input.MinimumAppVersion < 1 {
			return Device{}, ErrInvalidInput
		}
		device.MinimumAppVersion = *input.MinimumAppVersion
	}
	if err := s.store.SaveDevice(ctx, device); err != nil {
		return Device{}, err
	}
	return device, nil
}

func (s *Service) HeartbeatDevice(ctx context.Context, token string, input DeviceHeartbeatInput) (Device, error) {
	device, err := s.authenticateDevice(ctx, token, input.DeviceID, input.BranchID)
	if err != nil {
		return Device{}, err
	}
	now := s.now().UTC()
	device.AppVersion = input.AppVersion
	device.ScannerStatus = strings.TrimSpace(input.ScannerState)
	device.LastHeartbeatAt = &now
	if err := s.store.SaveDevice(ctx, device); err != nil {
		return Device{}, err
	}
	return device, nil
}

func (s *Service) EnrollBiometricSubject(ctx context.Context, actor Actor, memberID string, input EnrollBiometricInput) (BiometricSubject, error) {
	member, err := s.loadManageableMember(ctx, actor, memberID)
	if err != nil {
		return BiometricSubject{}, err
	}
	if actor.Role == RoleTrainer || strings.TrimSpace(input.SubjectReference) == "" {
		return BiometricSubject{}, ErrForbidden
	}
	statuses, err := s.MemberConsents(ctx, actor, memberID)
	if err != nil {
		return BiometricSubject{}, err
	}
	consented := false
	for _, status := range statuses {
		if status.Code == "biometric-consent" && status.Status == ConsentConsented {
			consented = true
			break
		}
	}
	if !consented {
		return BiometricSubject{}, ErrConflict
	}
	reference := strings.TrimSpace(input.SubjectReference)
	if _, lookupErr := s.store.GetBiometricSubject(ctx, reference); lookupErr == nil {
		return BiometricSubject{}, ErrConflict
	} else if !errors.Is(lookupErr, ErrNotFound) {
		return BiometricSubject{}, lookupErr
	}
	now := s.now().UTC()
	subject := BiometricSubject{Reference: reference, MemberID: memberID, Active: true, CreatedAt: now}
	if err := s.store.SaveBiometricSubject(ctx, subject); err != nil {
		return BiometricSubject{}, err
	}
	member.FingerprintState = "ENROLLED"
	audit := AuditEvent{ID: newID("audit"), ActorID: actor.ID, Action: "biometric.enrolled", SubjectID: memberID, BranchID: member.HomeBranchID, At: now}
	if err := s.store.SaveMemberWithAudit(ctx, member, audit); err != nil {
		return BiometricSubject{}, err
	}
	return subject, nil
}

func (s *Service) RevokeBiometricSubject(ctx context.Context, actor Actor, memberID, reference, reason string) (BiometricSubject, error) {
	member, err := s.loadManageableMember(ctx, actor, memberID)
	if err != nil {
		return BiometricSubject{}, err
	}
	if actor.Role == RoleTrainer || strings.TrimSpace(reason) == "" {
		return BiometricSubject{}, ErrForbidden
	}
	subject, err := s.store.GetBiometricSubject(ctx, reference)
	if err != nil {
		return BiometricSubject{}, err
	}
	if subject.MemberID != memberID || !subject.Active {
		return BiometricSubject{}, ErrConflict
	}
	now := s.now().UTC()
	subject.Active = false
	subject.RevokedAt = &now
	if err := s.store.SaveBiometricSubject(ctx, subject); err != nil {
		return BiometricSubject{}, err
	}
	member.FingerprintState = "REVOKED"
	audit := AuditEvent{ID: newID("audit"), ActorID: actor.ID, Action: "biometric.revoked", SubjectID: memberID, BranchID: member.HomeBranchID, Reason: strings.TrimSpace(reason), At: now}
	if err := s.store.SaveMemberWithAudit(ctx, member, audit); err != nil {
		return BiometricSubject{}, err
	}
	return subject, nil
}

func (s *Service) IssueAccessCode(ctx context.Context, actor Actor, memberID, branchID string) (IssueAccessCodeResult, error) {
	member, err := s.loadManageableMember(ctx, actor, memberID)
	if err != nil {
		return IssueAccessCodeResult{}, err
	}
	if actor.Role == RoleTrainer || !canAccessBranch(actor, branchID) || strings.TrimSpace(branchID) == "" {
		return IssueAccessCodeResult{}, ErrForbidden
	}
	now := s.now().UTC()
	if member.Status != MemberActive || member.Membership.Status != MembershipActive || now.Before(member.Membership.StartsOn) || !now.Before(member.Membership.ExpiresOn) {
		return IssueAccessCodeResult{}, ErrConflict
	}
	plain, err := secureToken(6)
	if err != nil {
		return IssueAccessCodeResult{}, err
	}
	code := AccessCode{ID: newID("access-code"), MemberID: memberID, BranchID: branchID, CodeHash: HashDeviceToken(plain), CreatedBy: actor.ID, CreatedAt: now, ExpiresAt: now.Add(10 * time.Minute)}
	if err := s.store.SaveAccessCode(ctx, code); err != nil {
		return IssueAccessCodeResult{}, err
	}
	return IssueAccessCodeResult{Code: code, PlainCode: plain}, nil
}

func (s *Service) EvaluateFallbackAccess(ctx context.Context, token string, input FallbackAccessInput) (AccessDecision, error) {
	if strings.TrimSpace(input.EventID) == "" || strings.TrimSpace(input.DeviceID) == "" || strings.TrimSpace(input.BranchID) == "" || strings.TrimSpace(input.Code) == "" {
		return AccessDecision{}, ErrInvalidInput
	}
	device, err := s.authenticateDevice(ctx, token, input.DeviceID, input.BranchID)
	if err != nil {
		return AccessDecision{}, err
	}
	if existing, found, lookupErr := s.store.GetAccessAttempt(ctx, input.EventID); lookupErr != nil {
		return AccessDecision{}, lookupErr
	} else if found {
		if existing.DeviceID != input.DeviceID || existing.BranchID != input.BranchID {
			return AccessDecision{}, ErrConflict
		}
		return existing.Decision, nil
	}
	now := s.now().UTC()
	occurredAt := input.OccurredAt.UTC()
	if input.OccurredAt.IsZero() {
		occurredAt = now
	}
	attempt := AccessAttempt{EventID: input.EventID, DeviceID: input.DeviceID, BranchID: input.BranchID, SubjectReference: "fallback-code", ScoreBand: "FALLBACK", OccurredAt: occurredAt, RecordedAt: now}
	deny := func(code, message string) (AccessDecision, error) {
		decision := AccessDecision{Granted: false, DecisionCode: code, SafeMessage: message, SupportCode: supportCode(input.EventID), ServerTime: now}
		attempt.Decision = decision
		if saveErr := s.store.SaveAccessAttempt(ctx, attempt, nil); saveErr != nil {
			return AccessDecision{}, saveErr
		}
		return decision, nil
	}
	if device.MinimumAppVersion > 0 && device.AppVersion < device.MinimumAppVersion {
		return deny("DEVICE_UPDATE_REQUIRED", "Kiosk perlu diperbarui sebelum menerima check-in")
	}
	code, err := s.store.GetAccessCodeByHash(ctx, HashDeviceToken(strings.TrimSpace(input.Code)))
	if errors.Is(err, ErrNotFound) || (err == nil && (code.UsedAt != nil || code.BranchID != input.BranchID || !occurredAt.Before(code.ExpiresAt))) {
		return deny("FALLBACK_INVALID", "Kode akses salah, sudah dipakai, atau kedaluwarsa")
	}
	if err != nil {
		return AccessDecision{}, err
	}
	member, err := s.store.GetMember(ctx, code.MemberID)
	if err != nil || member.Status != MemberActive || member.Membership.Status != MembershipActive || occurredAt.Before(member.Membership.StartsOn) || !occurredAt.Before(member.Membership.ExpiresOn) {
		return deny("MEMBERSHIP_INACTIVE", "Membership belum aktif")
	}
	if !strings.HasPrefix(member.Membership.PlanCode, "ALLCLUB") && member.HomeBranchID != input.BranchID {
		return deny("BRANCH_NOT_ALLOWED", "Paket belum berlaku di cabang ini")
	}
	attempt.MemberID = member.ID
	if _, found, findErr := s.store.FindRecentVisit(ctx, member.ID, input.BranchID, occurredAt.Add(-antiPassbackWindow), occurredAt); findErr != nil {
		return AccessDecision{}, findErr
	} else if found {
		return deny("ANTI_PASSBACK", "Check-in sudah tercatat beberapa saat lalu")
	}
	visit := Visit{ID: newID("visit"), MemberID: member.ID, BranchID: input.BranchID, DeviceID: input.DeviceID, EventID: input.EventID, CheckInAt: occurredAt, Source: "FALLBACK_CODE", Status: "VALID"}
	decision := AccessDecision{Granted: true, DecisionCode: "ACCESS_GRANTED", SafeMessage: "Check-in berhasil", VisitID: visit.ID, DisplayName: preferredNameFromMember(member), MembershipLabel: member.Membership.PlanName + " · Aktif", ServerTime: now}
	attempt.Decision = decision
	code.UsedAt = &now
	if err := s.store.ConsumeAccessCode(ctx, code, attempt, visit); err != nil {
		return AccessDecision{}, err
	}
	return decision, nil
}

func (s *Service) OfflineEntitlements(ctx context.Context, token, deviceID, branchID string) ([]OfflineEntitlement, error) {
	device, err := s.authenticateDevice(ctx, token, deviceID, branchID)
	if err != nil {
		return nil, err
	}
	if device.MinimumAppVersion > 0 && device.AppVersion < device.MinimumAppVersion {
		return nil, ErrConflict
	}
	subjects, err := s.store.ListBiometricSubjects(ctx, "")
	if err != nil {
		return nil, err
	}
	now := s.now().UTC()
	result := make([]OfflineEntitlement, 0)
	for _, subject := range subjects {
		if !subject.Active {
			continue
		}
		member, getErr := s.store.GetMember(ctx, subject.MemberID)
		if getErr != nil || member.Status != MemberActive || member.Membership.Status != MembershipActive || now.Before(member.Membership.StartsOn) || !now.Before(member.Membership.ExpiresOn) {
			continue
		}
		if !strings.HasPrefix(member.Membership.PlanCode, "ALLCLUB") && member.HomeBranchID != branchID {
			continue
		}
		result = append(result, OfflineEntitlement{SubjectReference: subject.Reference, MemberID: member.ID, DisplayName: preferredNameFromMember(member), MembershipLabel: member.Membership.PlanName + " · Aktif", StartsOn: member.Membership.StartsOn, ExpiresOn: member.Membership.ExpiresOn})
	}
	return result, nil
}

func (s *Service) CorrectVisit(ctx context.Context, actor Actor, visitID, reason string) (Visit, error) {
	if !actor.Authenticated {
		return Visit{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin && actor.Role != RoleAreaManager && actor.Role != RoleBranchAdmin {
		return Visit{}, ErrForbidden
	}
	visit, err := s.store.GetVisit(ctx, visitID)
	if err != nil {
		return Visit{}, err
	}
	if !canAccessBranch(actor, visit.BranchID) || strings.TrimSpace(reason) == "" || visit.Status == "VOIDED" {
		return Visit{}, ErrConflict
	}
	now := s.now().UTC()
	visit.Status = "VOIDED"
	visit.CorrectionReason = strings.TrimSpace(reason)
	visit.CorrectedBy = actor.ID
	visit.CorrectedAt = &now
	audit := AuditEvent{ID: newID("audit"), ActorID: actor.ID, Action: "visit.voided", SubjectID: visit.MemberID, BranchID: visit.BranchID, Reason: visit.CorrectionReason, At: now, Metadata: map[string]any{"visitId": visit.ID}}
	if err := s.store.SaveVisitCorrection(ctx, visit, audit); err != nil {
		return Visit{}, err
	}
	return visit, nil
}
