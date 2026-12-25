package httpapi

import (
	"errors"
	"net/http"

	"gymops/server/internal/gym"
)

func (h *handler) createBranch(w http.ResponseWriter, r *http.Request) {
	var input gym.CreateBranchInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data cabang tidak valid")
		return
	}
	branch, err := h.service.CreateBranch(r.Context(), actorFromContext(r.Context()), input)
	if err != nil {
		if errors.Is(err, gym.ErrConflict) {
			writeError(w, http.StatusConflict, "BRANCH_CODE_TAKEN", "Kode cabang sudah dipakai. Gunakan kode lain")
			return
		}
		writeServiceError(w, err)
		return
	}
	h.logger.Info("branch created", "actor", actorID(r), "branch", branch.ID, "code", branch.Code)
	writeJSON(w, http.StatusCreated, branch)
}

func (h *handler) updateBranch(w http.ResponseWriter, r *http.Request) {
	var input gym.UpdateBranchInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data cabang tidak valid")
		return
	}
	branch, err := h.service.UpdateBranch(r.Context(), actorFromContext(r.Context()), r.PathValue("branchID"), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("branch updated", "actor", actorID(r), "branch", branch.ID, "status", branch.Status)
	writeJSON(w, http.StatusOK, branch)
}
