package httpapi

import (
	"net/http"

	"gymops/server/internal/gym"
)

func (h *handler) listClasses(w http.ResponseWriter, r *http.Request) {
	classes, err := h.service.ListClasses(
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
	writeJSON(w, http.StatusOK, map[string]any{"items": classes})
}

func (h *handler) createClass(w http.ResponseWriter, r *http.Request) {
	var input gym.CreateClassInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data kelas tidak valid")
		return
	}
	trainerName := ""
	if input.TrainerID != "" {
		trainer, found, err := h.identity.LookupUser(r.Context(), input.TrainerID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Terjadi kendala. Coba kembali")
			return
		}
		if !found || !trainer.Active || trainer.Role != gym.RoleTrainer {
			writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Trainer tidak ditemukan atau nonaktif")
			return
		}
		trainerName = trainer.Name
	}
	class, err := h.service.CreateClass(r.Context(), actorFromContext(r.Context()), trainerName, input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("class created", "actor", actorID(r), "class", class.ID, "branch", class.BranchID)
	writeJSON(w, http.StatusCreated, class)
}

func (h *handler) updateClass(w http.ResponseWriter, r *http.Request) {
	var input gym.UpdateClassInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data kelas tidak valid")
		return
	}
	class, err := h.service.UpdateClass(r.Context(), actorFromContext(r.Context()), r.PathValue("classID"), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, class)
}

func (h *handler) classRoster(w http.ResponseWriter, r *http.Request) {
	class, bookings, err := h.service.ClassRoster(r.Context(), actorFromContext(r.Context()), r.PathValue("classID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"class": class, "bookings": bookings})
}

func (h *handler) bookClass(w http.ResponseWriter, r *http.Request) {
	var input struct {
		MemberID string `json:"memberId"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data booking tidak valid")
		return
	}
	booking, err := h.service.BookClass(r.Context(), actorFromContext(r.Context()), r.PathValue("classID"), input.MemberID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("class booked", "actor", actorID(r), "class", r.PathValue("classID"), "member", booking.MemberID, "status", booking.Status)
	writeJSON(w, http.StatusCreated, booking)
}

func (h *handler) updateClassBooking(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Status gym.BookingStatus `json:"status"`
	}
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data booking tidak valid")
		return
	}
	actor := actorFromContext(r.Context())
	bookingID := r.PathValue("bookingID")
	switch input.Status {
	case gym.BookingCancelled:
		promoted, didPromote, err := h.service.CancelBooking(r.Context(), actor, bookingID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		result := map[string]any{"cancelled": true, "promoted": nil}
		if didPromote {
			result["promoted"] = promoted
		}
		writeJSON(w, http.StatusOK, result)
	case gym.BookingAttended, gym.BookingNoShow:
		booking, err := h.service.MarkBookingAttendance(r.Context(), actor, bookingID, input.Status)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, booking)
	default:
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", "Status booking tidak valid")
	}
}
