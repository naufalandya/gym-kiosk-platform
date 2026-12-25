package httpapi

import (
	"net/http"
	"time"

	"gymops/server/internal/gym"
)

func shiftManager(role gym.Role) bool {
	return role == gym.RoleSuperadmin || role == gym.RoleAreaManager || role == gym.RoleBranchAdmin
}

func parseQueryTime(value string) time.Time {
	if value == "" {
		return time.Time{}
	}
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}
	}
	return t
}

func (h *handler) listShifts(w http.ResponseWriter, r *http.Request) {
	shifts, err := h.service.ListShifts(
		r.Context(),
		actorFromContext(r.Context()),
		r.URL.Query().Get("branch_id"),
		parseQueryTime(r.URL.Query().Get("from")),
		parseQueryTime(r.URL.Query().Get("to")),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": shifts})
}

func (h *handler) createShift(w http.ResponseWriter, r *http.Request) {
	var input gym.CreateShiftInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data shift tidak valid")
		return
	}
	staff, found, err := h.identity.LookupUser(r.Context(), input.StaffID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kendala. Coba kembali")
		return
	}
	if !found || !staff.Active {
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Staf tidak ditemukan atau nonaktif")
		return
	}
	shift, err := h.service.CreateShift(r.Context(), actorFromContext(r.Context()), staff.Name, input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("shift created", "actor", actorID(r), "shift", shift.ID, "staff", shift.StaffID, "branch", shift.BranchID)
	writeJSON(w, http.StatusCreated, shift)
}

func (h *handler) updateShift(w http.ResponseWriter, r *http.Request) {
	var input gym.UpdateShiftInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data shift tidak valid")
		return
	}
	shift, err := h.service.UpdateShift(r.Context(), actorFromContext(r.Context()), r.PathValue("shiftID"), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, shift)
}

// assignableStaff lists active staff a shift manager can schedule: all for
// superadmin, otherwise those whose branch scope intersects the actor's.
func (h *handler) assignableStaff(w http.ResponseWriter, r *http.Request) {
	actor := actorFromContext(r.Context())
	if !shiftManager(actor.Role) {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Anda tidak dapat mengatur shift")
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
	items := make([]map[string]any, 0, len(users))
	for _, user := range users {
		if !user.Active {
			continue
		}
		if actor.Role != gym.RoleSuperadmin && !scopeOverlap(scope, user.BranchScope) {
			continue
		}
		items = append(items, map[string]any{"id": user.ID, "name": user.Name, "role": user.Role, "branchScope": user.BranchScope})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func scopeOverlap(scope map[string]bool, branches []string) bool {
	for _, b := range branches {
		if scope[b] {
			return true
		}
	}
	return false
}
