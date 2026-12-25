package httpapi

import (
	"errors"
	"net/http"

	"gymops/server/internal/auth"
	"gymops/server/internal/gym"
)

func (h *handler) requireSuperadmin(w http.ResponseWriter, r *http.Request) (gym.Actor, bool) {
	actor := actorFromContext(r.Context())
	if actor.Role != gym.RoleSuperadmin {
		writeError(w, http.StatusForbidden, "FORBIDDEN", "Hanya superadmin yang dapat mengelola staf")
		return gym.Actor{}, false
	}
	return actor, true
}

func (h *handler) listStaff(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSuperadmin(w, r); !ok {
		return
	}
	users, err := h.identity.ListUsers(r.Context())
	if err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": users})
}

func (h *handler) createStaff(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSuperadmin(w, r); !ok {
		return
	}
	var input auth.CreateStaffInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data staf tidak valid")
		return
	}
	user, err := h.identity.CreateStaff(r.Context(), input)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.logger.Info("staff created", "actor", actorID(r), "staff", user.ID, "role", user.Role)
	writeJSON(w, http.StatusCreated, user)
}

func (h *handler) updateStaff(w http.ResponseWriter, r *http.Request) {
	actor, ok := h.requireSuperadmin(w, r)
	if !ok {
		return
	}
	userID := r.PathValue("userID")
	var input auth.UpdateStaffInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data staf tidak valid")
		return
	}
	if userID == actor.ID {
		if (input.Active != nil && !*input.Active) || (input.Role != nil && *input.Role != gym.RoleSuperadmin) {
			writeError(w, http.StatusBadRequest, "SELF_LOCKOUT", "Tidak dapat menonaktifkan atau menurunkan akun sendiri")
			return
		}
	}
	user, err := h.identity.UpdateStaff(r.Context(), userID, input)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.logger.Info("staff updated", "actor", actor.ID, "staff", user.ID, "role", user.Role, "active", user.Active)
	writeJSON(w, http.StatusOK, user)
}

func (h *handler) setStaffPassword(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSuperadmin(w, r); !ok {
		return
	}
	var input struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data tidak valid")
		return
	}
	if err := h.identity.SetStaffPassword(r.Context(), r.PathValue("userID"), input.Password); err != nil {
		writeAuthError(w, err)
		return
	}
	h.logger.Info("staff password reset", "actor", actorID(r), "staff", r.PathValue("userID"))
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) enableStaffMFA(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSuperadmin(w, r); !ok {
		return
	}
	secret, otpauthURL, err := h.identity.EnableMFA(r.Context(), r.PathValue("userID"))
	if err != nil {
		writeAuthError(w, err)
		return
	}
	h.logger.Info("staff mfa enabled", "actor", actorID(r), "staff", r.PathValue("userID"))
	writeJSON(w, http.StatusOK, map[string]any{"secret": secret, "otpauthUrl": otpauthURL})
}

func (h *handler) disableStaffMFA(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSuperadmin(w, r); !ok {
		return
	}
	if err := h.identity.DisableMFA(r.Context(), r.PathValue("userID")); err != nil {
		writeAuthError(w, err)
		return
	}
	h.logger.Info("staff mfa disabled", "actor", actorID(r), "staff", r.PathValue("userID"))
	w.WriteHeader(http.StatusNoContent)
}

func actorID(r *http.Request) string { return actorFromContext(r.Context()).ID }

func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrEmailTaken):
		writeError(w, http.StatusConflict, "EMAIL_TAKEN", "Email sudah terdaftar untuk staf lain")
	case errors.Is(err, auth.ErrUserNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Staf tidak ditemukan")
	case errors.Is(err, auth.ErrInvalidRole):
		writeError(w, http.StatusBadRequest, "INVALID_ROLE", "Role tidak valid")
	case errors.Is(err, auth.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Data staf belum lengkap. Password minimal 12 karakter")
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kendala. Coba kembali")
	}
}
