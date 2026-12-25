package httpapi

import (
	"net/http"

	"gymops/server/internal/gym"
)

// --- PT packages ---

func (h *handler) listPTPackages(w http.ResponseWriter, r *http.Request) {
	packages, err := h.service.ListPTPackages(r.Context(), actorFromContext(r.Context()))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": packages})
}

func (h *handler) createPTPackage(w http.ResponseWriter, r *http.Request) {
	var input gym.CreatePTPackageInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data paket PT tidak valid")
		return
	}
	pkg, err := h.service.CreatePTPackage(r.Context(), actorFromContext(r.Context()), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, pkg)
}

func (h *handler) updatePTPackage(w http.ResponseWriter, r *http.Request) {
	var input gym.UpdatePTPackageInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data paket PT tidak valid")
		return
	}
	pkg, err := h.service.UpdatePTPackage(r.Context(), actorFromContext(r.Context()), r.PathValue("code"), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, pkg)
}

// --- PT sessions ---

func (h *handler) listPTSessions(w http.ResponseWriter, r *http.Request) {
	sessions, err := h.service.ListPTSessions(
		r.Context(),
		actorFromContext(r.Context()),
		r.URL.Query().Get("branch_id"),
		r.URL.Query().Get("trainer_id"),
		parseQueryTime(r.URL.Query().Get("from")),
		parseQueryTime(r.URL.Query().Get("to")),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": sessions})
}

func (h *handler) createPTSession(w http.ResponseWriter, r *http.Request) {
	var input gym.CreatePTSessionInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data sesi PT tidak valid")
		return
	}
	trainer, found, err := h.identity.LookupUser(r.Context(), input.TrainerID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kendala. Coba kembali")
		return
	}
	if !found || !trainer.Active || trainer.Role != gym.RoleTrainer {
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Trainer tidak ditemukan atau nonaktif")
		return
	}
	session, err := h.service.CreatePTSession(r.Context(), actorFromContext(r.Context()), trainer.Name, input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("pt session created", "actor", actorID(r), "session", session.ID, "member", session.MemberID, "trainer", session.TrainerID)
	writeJSON(w, http.StatusCreated, session)
}

func (h *handler) updatePTSession(w http.ResponseWriter, r *http.Request) {
	var input gym.UpdatePTSessionInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data sesi PT tidak valid")
		return
	}
	session, err := h.service.UpdatePTSession(r.Context(), actorFromContext(r.Context()), r.PathValue("sessionID"), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, session)
}

// listTrainers returns active trainers a manager can book, filtered to scope.
func (h *handler) listTrainers(w http.ResponseWriter, r *http.Request) {
	actor := actorFromContext(r.Context())
	if !shiftManager(actor.Role) && actor.Role != gym.RoleFrontDesk {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Anda tidak dapat melihat daftar trainer")
		return
	}
	users, err := h.identity.ListUsers(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kendala. Coba kembali")
		return
	}
	scope := make(map[string]bool, len(actor.BranchScope))
	for _, b := range actor.BranchScope {
		scope[b] = true
	}
	items := make([]map[string]any, 0)
	for _, user := range users {
		if !user.Active || user.Role != gym.RoleTrainer {
			continue
		}
		if actor.Role != gym.RoleSuperadmin && len(user.BranchScope) > 0 && !scopeOverlap(scope, user.BranchScope) {
			continue
		}
		items = append(items, map[string]any{"id": user.ID, "name": user.Name, "branchScope": user.BranchScope})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}
