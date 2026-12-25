package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"gymops/server/internal/auth"
	"gymops/server/internal/gym"
)

type handler struct {
	service       *gym.Service
	identity      *auth.Service
	logger        *slog.Logger
	secureCookies bool
}

func NewHandler(service *gym.Service, identity *auth.Service, logger *slog.Logger, secureCookies bool) http.Handler {
	h := &handler{service: service, identity: identity, logger: logger, secureCookies: secureCookies}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", h.health)
	mux.HandleFunc("POST /api/v1/auth/login", h.login)
	mux.HandleFunc("POST /api/v1/auth/mfa/verify", h.verifyMFA)
	mux.HandleFunc("GET /api/v1/auth/session", h.session)
	mux.HandleFunc("POST /api/v1/auth/logout", h.logout)
	mux.HandleFunc("POST /api/v1/kiosk/access/evaluate", h.evaluateKioskAccess)
	mux.HandleFunc("POST /api/v1/kiosk/access/fallback", h.evaluateFallbackAccess)
	mux.HandleFunc("POST /api/v1/kiosk/access/sync", h.syncKioskAccess)
	mux.HandleFunc("GET /api/v1/kiosk/entitlements", h.kioskEntitlements)
	mux.HandleFunc("POST /api/v1/kiosk/heartbeat", h.kioskHeartbeat)
	mux.HandleFunc("GET /api/v1/visits", h.listVisits)
	mux.HandleFunc("POST /api/v1/visits/{visitID}/void", h.voidVisit)
	mux.HandleFunc("GET /api/v1/devices", h.listDevices)
	mux.HandleFunc("POST /api/v1/devices", h.registerDevice)
	mux.HandleFunc("PATCH /api/v1/devices/{deviceID}", h.updateDevice)
	mux.HandleFunc("GET /api/v1/plans", h.listPlans)
	mux.HandleFunc("POST /api/v1/plans", h.createPlan)
	mux.HandleFunc("PATCH /api/v1/plans/{planCode}", h.updatePlan)
	mux.HandleFunc("GET /api/v1/documents", h.listDocuments)
	mux.HandleFunc("POST /api/v1/documents", h.publishDocument)
	mux.HandleFunc("PATCH /api/v1/documents/{code}", h.updateDocument)
	mux.HandleFunc("GET /api/v1/members/{memberID}/consents", h.listMemberConsents)
	mux.HandleFunc("POST /api/v1/members/{memberID}/consents", h.recordConsent)
	mux.HandleFunc("GET /api/v1/branches", h.listBranches)
	mux.HandleFunc("POST /api/v1/branches", h.createBranch)
	mux.HandleFunc("PATCH /api/v1/branches/{branchID}", h.updateBranch)
	mux.HandleFunc("GET /api/v1/dashboard", h.dashboard)
	mux.HandleFunc("GET /api/v1/analytics", h.analytics)
	mux.HandleFunc("GET /api/v1/data-quality", h.dataQuality)
	mux.HandleFunc("GET /api/v1/exports", h.exportDataset)
	mux.HandleFunc("GET /api/v1/members", h.listMembers)
	mux.HandleFunc("GET /api/v1/members/search", h.searchMembers)
	mux.HandleFunc("POST /api/v1/members", h.registerMember)
	mux.HandleFunc("GET /api/v1/members/{memberID}", h.getMember)
	mux.HandleFunc("GET /api/v1/members/{memberID}/profile", h.getMemberProfile)
	mux.HandleFunc("POST /api/v1/members/{memberID}/cash-confirmations", h.confirmCash)
	mux.HandleFunc("POST /api/v1/members/{memberID}/biometric-subjects", h.enrollBiometricSubject)
	mux.HandleFunc("POST /api/v1/members/{memberID}/biometric-subjects/{reference}/revoke", h.revokeBiometricSubject)
	mux.HandleFunc("POST /api/v1/members/{memberID}/access-codes", h.issueAccessCode)
	mux.HandleFunc("POST /api/v1/members/{memberID}/membership/renew", h.renewMembership)
	mux.HandleFunc("POST /api/v1/members/{memberID}/membership/freeze", h.freezeMembership)
	mux.HandleFunc("POST /api/v1/members/{memberID}/membership/unfreeze", h.unfreezeMembership)
	mux.HandleFunc("POST /api/v1/members/{memberID}/membership/cancel", h.cancelMembership)
	mux.HandleFunc("POST /api/v1/members/{memberID}/membership/reactivate", h.reactivateMembership)
	mux.HandleFunc("POST /api/v1/members/{memberID}/cash-reversals", h.requestCashReversal)
	mux.HandleFunc("GET /api/v1/approvals", h.listApprovals)
	mux.HandleFunc("POST /api/v1/approvals/{approvalID}/approve", h.approveApproval)
	mux.HandleFunc("POST /api/v1/approvals/{approvalID}/reject", h.rejectApproval)
	mux.HandleFunc("GET /api/v1/classes", h.listClasses)
	mux.HandleFunc("POST /api/v1/classes", h.createClass)
	mux.HandleFunc("PATCH /api/v1/classes/{classID}", h.updateClass)
	mux.HandleFunc("GET /api/v1/classes/{classID}/bookings", h.classRoster)
	mux.HandleFunc("POST /api/v1/classes/{classID}/bookings", h.bookClass)
	mux.HandleFunc("PATCH /api/v1/class-bookings/{bookingID}", h.updateClassBooking)
	mux.HandleFunc("GET /api/v1/pt-packages", h.listPTPackages)
	mux.HandleFunc("POST /api/v1/pt-packages", h.createPTPackage)
	mux.HandleFunc("PATCH /api/v1/pt-packages/{code}", h.updatePTPackage)
	mux.HandleFunc("GET /api/v1/pt-sessions", h.listPTSessions)
	mux.HandleFunc("POST /api/v1/pt-sessions", h.createPTSession)
	mux.HandleFunc("PATCH /api/v1/pt-sessions/{sessionID}", h.updatePTSession)
	mux.HandleFunc("GET /api/v1/trainers", h.listTrainers)
	mux.HandleFunc("GET /api/v1/shifts", h.listShifts)
	mux.HandleFunc("POST /api/v1/shifts", h.createShift)
	mux.HandleFunc("PATCH /api/v1/shifts/{shiftID}", h.updateShift)
	mux.HandleFunc("GET /api/v1/staff/assignable", h.assignableStaff)
	mux.HandleFunc("GET /api/v1/staff", h.listStaff)
	mux.HandleFunc("POST /api/v1/staff", h.createStaff)
	mux.HandleFunc("PATCH /api/v1/staff/{userID}", h.updateStaff)
	mux.HandleFunc("POST /api/v1/staff/{userID}/password", h.setStaffPassword)
	mux.HandleFunc("POST /api/v1/staff/{userID}/mfa", h.enableStaffMFA)
	mux.HandleFunc("DELETE /api/v1/staff/{userID}/mfa", h.disableStaffMFA)
	mux.HandleFunc("OPTIONS /", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	return requestLogMiddleware(logger, corsMiddleware(authenticationMiddleware(identity, mux)))
}

func (h *handler) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Email atau password tidak valid")
		return
	}
	result, err := h.identity.Login(r.Context(), input.Email, input.Password)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Email atau password tidak cocok")
		return
	}
	if result.MFARequired {
		writeJSON(w, http.StatusAccepted, result)
		return
	}
	setSessionCookie(w, result.Session.Token, h.secureCookies)
	writeJSON(w, http.StatusOK, map[string]any{"user": result.User, "csrfToken": result.Session.CSRFToken})
}

func (h *handler) verifyMFA(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ChallengeID string `json:"challengeId"`
		Code        string `json:"code"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Kode MFA tidak valid")
		return
	}
	result, err := h.identity.VerifyMFA(r.Context(), input.ChallengeID, input.Code)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "INVALID_MFA", "Kode MFA salah atau sudah kedaluwarsa")
		return
	}
	setSessionCookie(w, result.Session.Token, h.secureCookies)
	writeJSON(w, http.StatusOK, map[string]any{"user": result.User, "csrfToken": result.Session.CSRFToken})
}

func (h *handler) session(w http.ResponseWriter, r *http.Request) {
	actor := actorFromContext(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"user": map[string]any{"id": actor.ID, "name": actor.Name, "role": actor.Role, "branchScope": actor.BranchScope}, "csrfToken": csrfFromContext(r.Context())})
}

func (h *handler) logout(w http.ResponseWriter, r *http.Request) {
	h.identity.Logout(r.Context(), sessionTokenFromContext(r.Context()))
	clearSessionCookie(w, h.secureCookies)
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "ok",
		"service": "gymops-api",
		"time":    time.Now().UTC(),
	})
}

func (h *handler) listBranches(w http.ResponseWriter, r *http.Request) {
	branches, err := h.service.ListBranches(r.Context(), actorFromContext(r.Context()))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": branches})
}

func (h *handler) dashboard(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.Dashboard(
		r.Context(),
		actorFromContext(r.Context()),
		r.URL.Query().Get("branch_id"),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *handler) listMembers(w http.ResponseWriter, r *http.Request) {
	members, err := h.service.ListMembers(
		r.Context(),
		actorFromContext(r.Context()),
		r.URL.Query().Get("branch_id"),
		r.URL.Query().Get("query"),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": members})
}

func (h *handler) searchMembers(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	members, err := h.service.SearchMembers(
		r.Context(),
		actorFromContext(r.Context()),
		r.URL.Query().Get("branch_id"),
		r.URL.Query().Get("query"),
		limit,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": members})
}

func (h *handler) getMember(w http.ResponseWriter, r *http.Request) {
	member, err := h.service.GetMember(
		r.Context(),
		actorFromContext(r.Context()),
		r.PathValue("memberID"),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, member)
}

func (h *handler) getMemberProfile(w http.ResponseWriter, r *http.Request) {
	profile, err := h.service.GetMemberProfile(r.Context(), actorFromContext(r.Context()), r.PathValue("memberID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, profile)
}

func (h *handler) registerMember(w http.ResponseWriter, r *http.Request) {
	var input gym.RegisterMemberInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data registrasi tidak valid")
		return
	}
	member, err := h.service.RegisterMember(r.Context(), actorFromContext(r.Context()), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, member)
}

func (h *handler) confirmCash(w http.ResponseWriter, r *http.Request) {
	var input gym.ConfirmCashInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data konfirmasi cash tidak valid")
		return
	}
	member, confirmation, err := h.service.ConfirmCash(
		r.Context(),
		actorFromContext(r.Context()),
		r.PathValue("memberID"),
		r.Header.Get("Idempotency-Key"),
		input,
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"member":       member,
		"confirmation": confirmation,
	})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, target any) error {
	defer r.Body.Close()
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	if decoder.Decode(&struct{}{}) == nil {
		return errors.New("request body contains multiple JSON values")
	}
	return nil
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, gym.ErrUnauthenticated):
		writeError(w, http.StatusUnauthorized, "UNAUTHENTICATED", "Silakan masuk kembali")
	case errors.Is(err, gym.ErrForbidden):
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Anda tidak memiliki akses untuk cabang atau tindakan ini")
	case errors.Is(err, gym.ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Data tidak ditemukan")
	case errors.Is(err, gym.ErrConflict):
		writeError(w, http.StatusConflict, "STATE_CONFLICT", "Status data sudah berubah. Muat ulang lalu coba lagi")
	case errors.Is(err, gym.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Data belum lengkap atau tidak valid")
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kendala. Coba kembali")
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin == "http://localhost:5173" || origin == "http://127.0.0.1:5173" {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key, X-CSRF-Token")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
		}
		next.ServeHTTP(w, r)
	})
}

func requestLogMiddleware(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"duration_ms", time.Since(started).Milliseconds(),
		)
	})
}
