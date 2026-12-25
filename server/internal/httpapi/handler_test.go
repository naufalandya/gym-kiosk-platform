package httpapi

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gymops/server/internal/auth"
	"gymops/server/internal/gym"
)

type handlerFixture struct {
	handler  http.Handler
	identity *auth.Service
	session  auth.Session
}

func testHandler(t *testing.T) handlerFixture {
	t.Helper()
	store := gym.NewMemoryStore()
	gym.SeedDemoData(store)
	service := gym.NewService(store, time.Now)
	identity := auth.NewService(auth.NewMemoryUserStore(), time.Now)
	hash, err := auth.PasswordHash("GymOpsDemo!2026")
	if err != nil {
		t.Fatal(err)
	}
	if err := identity.AddUser(auth.User{ID: "admin-1", Name: "Admin", Email: "admin@example.test", PasswordHash: hash, Role: gym.RoleSuperadmin}); err != nil {
		t.Fatal(err)
	}
	login, err := identity.Login(t.Context(), "admin@example.test", "GymOpsDemo!2026")
	if err != nil {
		t.Fatal(err)
	}
	return handlerFixture{handler: NewHandler(service, identity, slog.New(slog.NewTextHandler(io.Discard, nil)), false), identity: identity, session: *login.Session}
}

// staffSession creates an additional non-superadmin user and returns a session for it.
func (f handlerFixture) staffSession(t *testing.T, role gym.Role) auth.Session {
	t.Helper()
	staff, err := f.identity.CreateStaff(t.Context(), auth.CreateStaffInput{
		Name: "Front Desk", Email: "fd@example.test", Password: "FrontDeskPass1", Role: role, BranchScope: []string{"branch-jkt-selatan"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := f.identity.SetStaffPassword(t.Context(), staff.ID, "FrontDeskPass1"); err != nil {
		t.Fatal(err)
	}
	login, err := f.identity.Login(t.Context(), "fd@example.test", "FrontDeskPass1")
	if err != nil {
		t.Fatal(err)
	}
	return *login.Session
}

func TestHealth(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	response := httptest.NewRecorder()
	testHandler(t).handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", response.Code)
	}
}

func TestCashConfirmationEndpoint(t *testing.T) {
	body := `{"branchId":"branch-jkt-selatan","amountIdr":350000}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/members/member-002/cash-confirmations", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Idempotency-Key", "http-test-1")
	fixture := testHandler(t)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: fixture.session.Token})
	request.Header.Set("X-CSRF-Token", fixture.session.CSRFToken)
	response := httptest.NewRecorder()
	fixture.handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"status":"ACTIVE"`) {
		t.Fatalf("expected active member response: %s", response.Body.String())
	}
}

func TestProtectedEndpointRequiresSession(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/api/v1/members", nil)
	response := httptest.NewRecorder()
	testHandler(t).handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", response.Code)
	}
}

func TestMemberSearchEndpointIsScopedAndBounded(t *testing.T) {
	fixture := testHandler(t)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/members/search?query=Nadia&branch_id=branch-jkt-selatan&limit=5", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: fixture.session.Token})
	response := httptest.NewRecorder()
	fixture.handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"memberNumber":"GO-001284"`) {
		t.Fatalf("expected Nadia in member search, got %d: %s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), `"fullName":"Ayu Lestari"`) {
		t.Fatalf("member search leaked a non-matching member: %s", response.Body.String())
	}
}

func TestVisitSearchReturnsMemberIdentity(t *testing.T) {
	fixture := testHandler(t)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/visits?query=Nadia&limit=10", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: fixture.session.Token})
	response := httptest.NewRecorder()
	fixture.handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"memberName":"Nadia Putri"`) || !strings.Contains(response.Body.String(), `"memberNumber":"GO-001284"`) {
		t.Fatalf("expected enriched Nadia visits, got %d: %s", response.Code, response.Body.String())
	}
	if strings.Contains(response.Body.String(), `"memberName":"Ayu Lestari"`) {
		t.Fatalf("visit search returned a non-matching member: %s", response.Body.String())
	}
}

func TestKioskAccessAndVisitList(t *testing.T) {
	fixture := testHandler(t)
	body := `{"eventId":"http-kiosk-event","deviceId":"device-jks-kiosk-01","branchId":"branch-jkt-selatan","subjectReference":"subject-active-001","scoreBand":"ACCEPTED","occurredAt":"2026-09-15T08:00:00Z","offline":false}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/kiosk/access/evaluate", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer gymops-kiosk-demo-token")
	response := httptest.NewRecorder()
	fixture.handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"granted":true`) {
		t.Fatalf("expected kiosk access grant, got %d: %s", response.Code, response.Body.String())
	}

	visitsRequest := httptest.NewRequest(http.MethodGet, "/api/v1/visits?branch_id=branch-jkt-selatan", nil)
	visitsRequest.AddCookie(&http.Cookie{Name: sessionCookieName, Value: fixture.session.Token})
	visitsResponse := httptest.NewRecorder()
	fixture.handler.ServeHTTP(visitsResponse, visitsRequest)
	if visitsResponse.Code != http.StatusOK || !strings.Contains(visitsResponse.Body.String(), `"eventId":"http-kiosk-event"`) {
		t.Fatalf("expected visit in list, got %d: %s", visitsResponse.Code, visitsResponse.Body.String())
	}
}

func TestKioskAccessRejectsMissingDeviceCredential(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/kiosk/access/evaluate", strings.NewReader(`{}`))
	response := httptest.NewRecorder()
	testHandler(t).handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d: %s", response.Code, response.Body.String())
	}
}

func TestCreateStaffEndpoint(t *testing.T) {
	fixture := testHandler(t)
	body := `{"name":"Ayu Front Desk","email":"ayu.fd@example.test","password":"FrontDeskPass1","role":"FRONT_DESK","branchScope":["branch-bekasi"]}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/staff", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: fixture.session.Token})
	request.Header.Set("X-CSRF-Token", fixture.session.CSRFToken)
	response := httptest.NewRecorder()
	fixture.handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", response.Code, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"role":"FRONT_DESK"`) || !strings.Contains(response.Body.String(), `"active":true`) {
		t.Fatalf("unexpected create response: %s", response.Body.String())
	}
}

func TestStaffEndpointRejectsNonSuperadmin(t *testing.T) {
	fixture := testHandler(t)
	staff := fixture.staffSession(t, gym.RoleFrontDesk)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/staff", nil)
	request.AddCookie(&http.Cookie{Name: sessionCookieName, Value: staff.Token})
	response := httptest.NewRecorder()
	fixture.handler.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-superadmin, got %d: %s", response.Code, response.Body.String())
	}
}

func TestLoginCreatesSecureSession(t *testing.T) {
	fixture := testHandler(t)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(`{"email":"admin@example.test","password":"GymOpsDemo!2026"}`))
	request.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	fixture.handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", response.Code, response.Body.String())
	}
	if len(response.Result().Cookies()) != 1 || !response.Result().Cookies()[0].HttpOnly {
		t.Fatal("expected HttpOnly session cookie")
	}
}
