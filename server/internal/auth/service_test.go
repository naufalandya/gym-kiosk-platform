package auth

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"gymops/server/internal/gym"
)

func TestLoginMFAAndSessionLifecycle(t *testing.T) {
	now := time.Date(2026, 9, 15, 10, 0, 0, 0, time.UTC)
	service := NewService(NewMemoryUserStore(), func() time.Time { return now })
	hash, err := PasswordHash("GymOpsDemo!2026")
	if err != nil {
		t.Fatal(err)
	}
	if err := service.AddUser(User{ID: "admin-1", Name: "Admin", Email: "ADMIN@example.test", PasswordHash: hash, Role: gym.RoleSuperadmin, MFAEnabled: true, MFASecret: "JBSWY3DPEHPK3PXP"}); err != nil {
		t.Fatal(err)
	}

	result, err := service.Login(context.Background(), "admin@example.test", "GymOpsDemo!2026")
	if err != nil || !result.MFARequired || result.ChallengeID == "" {
		t.Fatalf("expected MFA challenge, result=%+v err=%v", result, err)
	}
	code, err := CurrentTOTP("JBSWY3DPEHPK3PXP", now)
	if err != nil {
		t.Fatal(err)
	}
	verified, err := service.VerifyMFA(context.Background(), result.ChallengeID, code)
	if err != nil || verified.Session == nil {
		t.Fatalf("verify MFA: %v", err)
	}
	session, err := service.GetSession(context.Background(), verified.Session.Token)
	if err != nil || session.User.ID != "admin-1" || session.CSRFToken == "" {
		t.Fatalf("get session: %+v %v", session, err)
	}
	service.Logout(context.Background(), session.Token)
	if _, err := service.GetSession(context.Background(), session.Token); !errors.Is(err, ErrInvalidSession) {
		t.Fatalf("expected invalid session, got %v", err)
	}
}

func TestLoginRejectsInvalidPassword(t *testing.T) {
	service := NewService(NewMemoryUserStore(), time.Now)
	hash, _ := PasswordHash("GymOpsDemo!2026")
	_ = service.AddUser(User{ID: "admin-1", Name: "Admin", Email: "admin@example.test", PasswordHash: hash, Role: gym.RoleSuperadmin})
	if _, err := service.Login(context.Background(), "admin@example.test", "wrong-password"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected invalid credentials, got %v", err)
	}
}

func TestCreateStaffAndDeactivateBlocksLogin(t *testing.T) {
	ctx := context.Background()
	service := NewService(NewMemoryUserStore(), time.Now)

	staff, err := service.CreateStaff(ctx, CreateStaffInput{
		Name:        "Front Desk Bekasi",
		Email:       "fd.bekasi@example.test",
		Password:    "FrontDeskPass1",
		Role:        gym.RoleFrontDesk,
		BranchScope: []string{"branch-bekasi", "branch-bekasi", " "},
	})
	if err != nil {
		t.Fatalf("create staff: %v", err)
	}
	if !staff.Active || len(staff.BranchScope) != 1 || staff.BranchScope[0] != "branch-bekasi" {
		t.Fatalf("unexpected staff: %+v", staff)
	}

	if _, err := service.CreateStaff(ctx, CreateStaffInput{Name: "Dup", Email: "FD.BEKASI@example.test", Password: "AnotherPass12", Role: gym.RoleFrontDesk}); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("expected email taken, got %v", err)
	}
	if _, err := service.CreateStaff(ctx, CreateStaffInput{Name: "Short", Email: "x@example.test", Password: "short", Role: gym.RoleFrontDesk}); !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected invalid input for short password, got %v", err)
	}
	if _, err := service.CreateStaff(ctx, CreateStaffInput{Name: "Bad", Email: "y@example.test", Password: "ValidPassword12", Role: gym.Role("GHOST")}); !errors.Is(err, ErrInvalidRole) {
		t.Fatalf("expected invalid role, got %v", err)
	}

	if _, err := service.Login(ctx, "fd.bekasi@example.test", "FrontDeskPass1"); err != nil {
		t.Fatalf("expected active staff to log in, got %v", err)
	}

	inactive := false
	if _, err := service.UpdateStaff(ctx, staff.ID, UpdateStaffInput{Active: &inactive}); err != nil {
		t.Fatalf("deactivate staff: %v", err)
	}
	if _, err := service.Login(ctx, "fd.bekasi@example.test", "FrontDeskPass1"); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("expected deactivated staff to be rejected, got %v", err)
	}
}

func TestEnableMFAProducesUsableSecret(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 9, 15, 10, 0, 0, 0, time.UTC)
	service := NewService(NewMemoryUserStore(), func() time.Time { return now })
	staff, err := service.CreateStaff(ctx, CreateStaffInput{Name: "Area", Email: "area@example.test", Password: "AreaManager123", Role: gym.RoleAreaManager})
	if err != nil {
		t.Fatalf("create staff: %v", err)
	}
	secret, otpauthURL, err := service.EnableMFA(ctx, staff.ID)
	if err != nil {
		t.Fatalf("enable mfa: %v", err)
	}
	if secret == "" || !strings.Contains(otpauthURL, "otpauth://totp/GymOps:") {
		t.Fatalf("unexpected otpauth: %q %q", secret, otpauthURL)
	}
	login, err := service.Login(ctx, "area@example.test", "AreaManager123")
	if err != nil || !login.MFARequired {
		t.Fatalf("expected MFA required after enable, got %+v %v", login, err)
	}
	code, err := CurrentTOTP(secret, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.VerifyMFA(ctx, login.ChallengeID, code); err != nil {
		t.Fatalf("verify mfa with generated secret: %v", err)
	}
}
