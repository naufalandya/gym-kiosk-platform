package gym

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
)

const antiPassbackWindow = 5 * time.Minute

const fingerprintAcceptThreshold = 80

type RegisterDeviceInput struct {
	BranchID string `json:"branchId"`
	Name     string `json:"name"`
}

type RegisteredDevice struct {
	Device Device `json:"device"`
	Token  string `json:"token"`
}

func HashDeviceToken(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}

func (s *Service) RegisterDevice(ctx context.Context, actor Actor, input RegisterDeviceInput) (RegisteredDevice, error) {
	if !actor.Authenticated {
		return RegisteredDevice{}, ErrUnauthenticated
	}
	if actor.Role != RoleSuperadmin {
		return RegisteredDevice{}, ErrForbidden
	}
	if strings.TrimSpace(input.BranchID) == "" || strings.TrimSpace(input.Name) == "" {
		return RegisteredDevice{}, ErrInvalidInput
	}
	if _, err := s.store.GetBranch(ctx, input.BranchID); err != nil {
		return RegisteredDevice{}, err
	}
	token, err := secureToken(32)
	if err != nil {
		return RegisteredDevice{}, err
	}
	now := s.now().UTC()
	device := Device{ID: newID("device"), BranchID: input.BranchID, Name: strings.TrimSpace(input.Name), TokenHash: HashDeviceToken(token), Active: true, AppVersion: 1, MinimumAppVersion: 1, ScannerStatus: "PENDING", CreatedAt: now}
	if err := s.store.SaveDevice(ctx, device); err != nil {
		return RegisteredDevice{}, err
	}
	return RegisteredDevice{Device: device, Token: token}, nil
}

func (s *Service) EvaluateAccess(ctx context.Context, deviceToken string, input AccessEvaluationInput) (AccessDecision, error) {
	if strings.TrimSpace(input.EventID) == "" || strings.TrimSpace(input.DeviceID) == "" || strings.TrimSpace(input.BranchID) == "" || strings.TrimSpace(input.SubjectReference) == "" {
		return AccessDecision{}, ErrInvalidInput
	}
	device, err := s.authenticateDevice(ctx, deviceToken, input.DeviceID, input.BranchID)
	if err != nil {
		return AccessDecision{}, err
	}
	if existing, found, err := s.store.GetAccessAttempt(ctx, input.EventID); err != nil {
		return AccessDecision{}, err
	} else if found {
		if existing.DeviceID != input.DeviceID || existing.BranchID != input.BranchID || existing.SubjectReference != input.SubjectReference {
			return AccessDecision{}, ErrConflict
		}
		return existing.Decision, nil
	}
	now := s.now().UTC()
	occurredAt := input.OccurredAt.UTC()
	if input.OccurredAt.IsZero() {
		occurredAt = now
	}
	attempt := AccessAttempt{EventID: input.EventID, DeviceID: input.DeviceID, BranchID: input.BranchID, SubjectReference: input.SubjectReference, ScoreBand: input.ScoreBand, MatchScore: input.MatchScore, Offline: input.Offline, OccurredAt: occurredAt, RecordedAt: now}

	deny := func(code, message string) (AccessDecision, error) {
		decision := AccessDecision{Granted: false, DecisionCode: code, SafeMessage: message, SupportCode: supportCode(input.EventID), ServerTime: now}
		attempt.Decision = decision
		if err := s.store.SaveAccessAttempt(ctx, attempt, nil); err != nil {
			return AccessDecision{}, err
		}
		return decision, nil
	}
	if device.MinimumAppVersion > 0 && device.AppVersion < device.MinimumAppVersion {
		return deny("DEVICE_UPDATE_REQUIRED", "Kiosk perlu diperbarui sebelum menerima check-in")
	}
	if input.ScoreBand != "ACCEPTED" || (input.MatchScore > 0 && input.MatchScore < fingerprintAcceptThreshold) {
		return deny("MATCH_REVIEW", "Hasil fingerprint perlu diverifikasi staf")
	}
	subject, err := s.store.GetBiometricSubject(ctx, input.SubjectReference)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return AccessDecision{}, err
	}
	if errors.Is(err, ErrNotFound) || !subject.Active {
		return deny("BIOMETRIC_NOT_FOUND", "Fingerprint belum terdaftar atau sudah dicabut")
	}
	member, err := s.store.GetMember(ctx, subject.MemberID)
	if err != nil && !errors.Is(err, ErrNotFound) {
		return AccessDecision{}, err
	}
	if errors.Is(err, ErrNotFound) {
		return deny("MEMBER_NOT_FOUND", "Data member belum dapat diverifikasi")
	}
	attempt.MemberID = member.ID
	if member.Status != MemberActive || member.Membership.Status != MembershipActive {
		return deny("MEMBERSHIP_INACTIVE", "Membership belum aktif")
	}
	if occurredAt.Before(member.Membership.StartsOn) || !occurredAt.Before(member.Membership.ExpiresOn) {
		return deny("OUTSIDE_MEMBERSHIP_PERIOD", "Membership belum mulai atau sudah berakhir")
	}
	if !strings.HasPrefix(member.Membership.PlanCode, "ALLCLUB") && member.HomeBranchID != input.BranchID {
		return deny("BRANCH_NOT_ALLOWED", "Paket belum berlaku di cabang ini")
	}
	if recent, found, err := s.store.FindRecentVisit(ctx, member.ID, input.BranchID, occurredAt.Add(-antiPassbackWindow), occurredAt); err != nil {
		return AccessDecision{}, err
	} else if found {
		decision := AccessDecision{Granted: false, DecisionCode: "ANTI_PASSBACK", SafeMessage: "Check-in sudah tercatat beberapa saat lalu", SupportCode: supportCode(input.EventID), VisitID: recent.ID, ServerTime: now}
		attempt.Decision = decision
		if err := s.store.SaveAccessAttempt(ctx, attempt, nil); err != nil {
			return AccessDecision{}, err
		}
		return decision, nil
	}
	visit := Visit{ID: newID("visit"), MemberID: member.ID, BranchID: input.BranchID, DeviceID: input.DeviceID, EventID: input.EventID, CheckInAt: occurredAt, Source: "FINGERPRINT", Status: "VALID"}
	decision := AccessDecision{Granted: true, DecisionCode: "ACCESS_GRANTED", SafeMessage: "Check-in berhasil", VisitID: visit.ID, DisplayName: preferredNameFromMember(member), MembershipLabel: member.Membership.PlanName + " · Aktif", ServerTime: now}
	attempt.Decision = decision
	if err := s.store.SaveAccessAttempt(ctx, attempt, &visit); err != nil {
		if err == ErrConflict {
			if existing, found, lookupErr := s.store.GetAccessAttempt(ctx, input.EventID); lookupErr == nil && found {
				return existing.Decision, nil
			}
		}
		return AccessDecision{}, err
	}
	return decision, nil
}

func (s *Service) authenticateDevice(ctx context.Context, deviceToken, deviceID, branchID string) (Device, error) {
	device, err := s.store.GetDevice(ctx, deviceID)
	if err != nil || !device.Active || device.BranchID != branchID || subtle.ConstantTimeCompare(device.TokenHash, HashDeviceToken(deviceToken)) != 1 {
		return Device{}, ErrUnauthenticated
	}
	return device, nil
}

func (s *Service) ListVisits(ctx context.Context, actor Actor, branchID, query string, limit int) ([]Visit, error) {
	if !actor.Authenticated {
		return nil, ErrUnauthenticated
	}
	if branchID != "" && !canAccessBranch(actor, branchID) {
		return nil, ErrForbidden
	}
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	visits, err := s.store.ListVisits(ctx, branchID, query, limit)
	if err != nil {
		return nil, err
	}
	if actor.Role == RoleSuperadmin || branchID != "" {
		return visits, nil
	}
	filtered := make([]Visit, 0, len(visits))
	for _, visit := range visits {
		if canAccessBranch(actor, visit.BranchID) {
			filtered = append(filtered, visit)
		}
	}
	return filtered, nil
}

func secureToken(size int) (string, error) {
	buffer := make([]byte, size)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}

func supportCode(eventID string) string {
	hash := sha256.Sum256([]byte(eventID))
	return fmt.Sprintf("K-%02X%02X", hash[0], hash[1])
}

func preferredNameFromMember(member Member) string {
	if strings.TrimSpace(member.PreferredName) != "" {
		return member.PreferredName
	}
	parts := strings.Fields(member.FullName)
	if len(parts) > 0 {
		return parts[0]
	}
	return "Member"
}
