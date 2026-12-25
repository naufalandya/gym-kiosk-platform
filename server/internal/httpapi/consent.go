package httpapi

import (
	"net/http"

	"gymops/server/internal/gym"
)

func (h *handler) listDocuments(w http.ResponseWriter, r *http.Request) {
	docs, err := h.service.ListDocuments(r.Context(), actorFromContext(r.Context()))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": docs})
}

func (h *handler) publishDocument(w http.ResponseWriter, r *http.Request) {
	var input gym.PublishDocumentInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data dokumen tidak valid")
		return
	}
	doc, err := h.service.PublishDocument(r.Context(), actorFromContext(r.Context()), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("document published", "actor", actorID(r), "document", doc.Code, "version", doc.Version)
	writeJSON(w, http.StatusCreated, doc)
}

func (h *handler) updateDocument(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Active *bool `json:"active"`
	}
	if err := decodeJSON(w, r, &input); err != nil || input.Active == nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data dokumen tidak valid")
		return
	}
	doc, err := h.service.SetDocumentActive(r.Context(), actorFromContext(r.Context()), r.PathValue("code"), *input.Active)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("document updated", "actor", actorID(r), "document", doc.Code, "active", doc.Active)
	writeJSON(w, http.StatusOK, doc)
}

func (h *handler) listMemberConsents(w http.ResponseWriter, r *http.Request) {
	statuses, err := h.service.MemberConsents(r.Context(), actorFromContext(r.Context()), r.PathValue("memberID"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": statuses})
}

func (h *handler) recordConsent(w http.ResponseWriter, r *http.Request) {
	var input gym.RecordConsentInput
	if err := decodeJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_JSON", "Data consent tidak valid")
		return
	}
	record, err := h.service.RecordConsent(r.Context(), actorFromContext(r.Context()), r.PathValue("memberID"), input)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	h.logger.Info("consent recorded", "actor", actorID(r), "member", record.MemberID, "document", record.DocumentCode, "version", record.DocumentVersion)
	writeJSON(w, http.StatusCreated, record)
}
