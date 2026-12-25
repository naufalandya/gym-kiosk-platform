package httpapi

import (
	"net/http"

	"gymops/server/internal/gym"
)

func (h *handler) renewMembership(w http.ResponseWriter, r *http.Request) {
	var input gym.RenewMembershipInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data perpanjangan tidak valid")
		return
	}
	member, err := h.service.RenewMembership(r.Context(), actorFromContext(r.Context()), r.PathValue("memberID"), input)
	h.writeMembershipResult(w, member, err)
}

func (h *handler) freezeMembership(w http.ResponseWriter, r *http.Request) {
	var input gym.FreezeMembershipInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data pembekuan tidak valid")
		return
	}
	member, err := h.service.FreezeMembership(r.Context(), actorFromContext(r.Context()), r.PathValue("memberID"), input)
	h.writeMembershipResult(w, member, err)
}

func (h *handler) unfreezeMembership(w http.ResponseWriter, r *http.Request) {
	var input gym.ReasonInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data tidak valid")
		return
	}
	member, err := h.service.UnfreezeMembership(r.Context(), actorFromContext(r.Context()), r.PathValue("memberID"), input.Reason)
	h.writeMembershipResult(w, member, err)
}

func (h *handler) cancelMembership(w http.ResponseWriter, r *http.Request) {
	var input gym.ReasonInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data pembatalan tidak valid")
		return
	}
	member, err := h.service.CancelMembership(r.Context(), actorFromContext(r.Context()), r.PathValue("memberID"), input.Reason)
	h.writeMembershipResult(w, member, err)
}

func (h *handler) reactivateMembership(w http.ResponseWriter, r *http.Request) {
	var input gym.ReactivateMembershipInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data reaktivasi tidak valid")
		return
	}
	member, err := h.service.ReactivateMembership(r.Context(), actorFromContext(r.Context()), r.PathValue("memberID"), input)
	h.writeMembershipResult(w, member, err)
}

func (h *handler) writeMembershipResult(w http.ResponseWriter, member gym.Member, err error) {
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"member": member})
}
