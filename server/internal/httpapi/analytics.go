package httpapi

import "net/http"

func (h *handler) analytics(w http.ResponseWriter, r *http.Request) {
	summary, err := h.service.Analytics(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("branch_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, summary)
}
