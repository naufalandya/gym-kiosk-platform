package httpapi

import (
	"net/http"
	"strconv"
	"strings"

	"gymops/server/internal/gym"
)

func (h *handler) evaluateKioskAccess(w http.ResponseWriter, r *http.Request) {
	token, ok := kioskToken(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "DEVICE_UNAUTHENTICATED", "Kiosk belum terautentikasi")
		return
	}
	var input gym.AccessEvaluationInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data fingerprint tidak valid")
		return
	}
	decision, err := h.service.EvaluateAccess(r.Context(), token, input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, decision)
}

func (h *handler) evaluateFallbackAccess(w http.ResponseWriter, r *http.Request) {
	token, ok := kioskToken(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "DEVICE_UNAUTHENTICATED", "Kiosk belum terautentikasi")
		return
	}
	var input gym.FallbackAccessInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Kode akses tidak valid")
		return
	}
	decision, err := h.service.EvaluateFallbackAccess(r.Context(), token, input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, decision)
}

func (h *handler) syncKioskAccess(w http.ResponseWriter, r *http.Request) {
	token, ok := kioskToken(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "DEVICE_UNAUTHENTICATED", "Kiosk belum terautentikasi")
		return
	}
	var input struct {
		Events []gym.AccessEvaluationInput `json:"events"`
	}
	if err := decodeJSON(w, r, &input); err != nil || len(input.Events) > 200 {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Antrean sinkronisasi tidak valid")
		return
	}
	results := make([]gym.AccessDecision, 0, len(input.Events))
	for _, event := range input.Events {
		decision, err := h.service.EvaluateAccess(r.Context(), token, event)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		results = append(results, decision)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": results})
}

func (h *handler) kioskEntitlements(w http.ResponseWriter, r *http.Request) {
	token, ok := kioskToken(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "DEVICE_UNAUTHENTICATED", "Kiosk belum terautentikasi")
		return
	}
	items, err := h.service.OfflineEntitlements(r.Context(), token, r.URL.Query().Get("device_id"), r.URL.Query().Get("branch_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *handler) kioskHeartbeat(w http.ResponseWriter, r *http.Request) {
	token, ok := kioskToken(r)
	if !ok {
		writeError(w, http.StatusUnauthorized, "DEVICE_UNAUTHENTICATED", "Kiosk belum terautentikasi")
		return
	}
	var input gym.DeviceHeartbeatInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Heartbeat perangkat tidak valid")
		return
	}
	device, err := h.service.HeartbeatDevice(r.Context(), token, input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"device": device, "updateRequired": device.MinimumAppVersion > device.AppVersion})
}

func (h *handler) listVisits(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	visits, err := h.service.ListVisits(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("branch_id"), r.URL.Query().Get("query"), limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": visits})
}

func (h *handler) registerDevice(w http.ResponseWriter, r *http.Request) {
	var input gym.RegisterDeviceInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data perangkat tidak valid")
		return
	}
	device, err := h.service.RegisterDevice(r.Context(), actorFromContext(r.Context()), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("attendance device registered", "actor", actorID(r), "device", device.Device.ID, "branch", device.Device.BranchID)
	writeJSON(w, http.StatusCreated, device)
}

func (h *handler) listDevices(w http.ResponseWriter, r *http.Request) {
	devices, err := h.service.ListDevices(r.Context(), actorFromContext(r.Context()))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": devices})
}

func (h *handler) updateDevice(w http.ResponseWriter, r *http.Request) {
	var input gym.UpdateDeviceInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Konfigurasi perangkat tidak valid")
		return
	}
	device, err := h.service.UpdateDevice(r.Context(), actorFromContext(r.Context()), r.PathValue("deviceID"), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, device)
}

func (h *handler) enrollBiometricSubject(w http.ResponseWriter, r *http.Request) {
	var input gym.EnrollBiometricInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data enrollment tidak valid")
		return
	}
	subject, err := h.service.EnrollBiometricSubject(r.Context(), actorFromContext(r.Context()), r.PathValue("memberID"), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, subject)
}

func (h *handler) revokeBiometricSubject(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Alasan pencabutan tidak valid")
		return
	}
	subject, err := h.service.RevokeBiometricSubject(r.Context(), actorFromContext(r.Context()), r.PathValue("memberID"), r.PathValue("reference"), input.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, subject)
}

func (h *handler) issueAccessCode(w http.ResponseWriter, r *http.Request) {
	var input struct {
		BranchID string `json:"branchId"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Cabang fallback tidak valid")
		return
	}
	result, err := h.service.IssueAccessCode(r.Context(), actorFromContext(r.Context()), r.PathValue("memberID"), input.BranchID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, result)
}

func (h *handler) voidVisit(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Reason string `json:"reason"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Alasan koreksi tidak valid")
		return
	}
	visit, err := h.service.CorrectVisit(r.Context(), actorFromContext(r.Context()), r.PathValue("visitID"), input.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, visit)
}

func kioskToken(r *http.Request) (string, bool) {
	const prefix = "Bearer "
	authorization := r.Header.Get("Authorization")
	if !strings.HasPrefix(authorization, prefix) {
		return "", false
	}
	token := strings.TrimSpace(strings.TrimPrefix(authorization, prefix))
	return token, token != ""
}
