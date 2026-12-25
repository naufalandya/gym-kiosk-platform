package httpapi

import (
	"net/http"

	"gymops/server/internal/gym"
)

func (h *handler) requestCashReversal(w http.ResponseWriter, r *http.Request) {
	var input gym.RequestCashReversalInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data pembatalan cash tidak valid")
		return
	}
	request, err := h.service.RequestCashReversal(r.Context(), actorFromContext(r.Context()), r.PathValue("memberID"), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("cash reversal requested", "actor", actorID(r), "member", request.SubjectID, "confirmation", request.TargetID)
	writeJSON(w, http.StatusCreated, request)
}

func (h *handler) listApprovals(w http.ResponseWriter, r *http.Request) {
	requests, err := h.service.ListApprovals(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("status"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": requests})
}

func (h *handler) approveApproval(w http.ResponseWriter, r *http.Request) {
	var input gym.ReasonInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data persetujuan tidak valid")
		return
	}
	request, err := h.service.ApproveCashReversal(r.Context(), actorFromContext(r.Context()), r.PathValue("approvalID"), input.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("approval approved", "actor", actorID(r), "approval", request.ID)
	writeJSON(w, http.StatusOK, request)
}

func (h *handler) rejectApproval(w http.ResponseWriter, r *http.Request) {
	var input gym.ReasonInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data penolakan tidak valid")
		return
	}
	request, err := h.service.RejectApproval(r.Context(), actorFromContext(r.Context()), r.PathValue("approvalID"), input.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("approval rejected", "actor", actorID(r), "approval", request.ID)
	writeJSON(w, http.StatusOK, request)
}
