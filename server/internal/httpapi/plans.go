package httpapi

import (
	"net/http"

	"gymops/server/internal/gym"
)

func (h *handler) listPlans(w http.ResponseWriter, r *http.Request) {
	plans, err := h.service.ListPlans(r.Context(), actorFromContext(r.Context()))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": plans})
}

func (h *handler) createPlan(w http.ResponseWriter, r *http.Request) {
	var input gym.CreatePlanInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data paket tidak valid")
		return
	}
	plan, err := h.service.CreatePlan(r.Context(), actorFromContext(r.Context()), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("plan created", "actor", actorID(r), "plan", plan.Code)
	writeJSON(w, http.StatusCreated, plan)
}

func (h *handler) updatePlan(w http.ResponseWriter, r *http.Request) {
	var input gym.UpdatePlanInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data paket tidak valid")
		return
	}
	plan, err := h.service.UpdatePlan(r.Context(), actorFromContext(r.Context()), r.PathValue("planCode"), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("plan updated", "actor", actorID(r), "plan", plan.Code, "active", plan.Active)
	writeJSON(w, http.StatusOK, plan)
}
