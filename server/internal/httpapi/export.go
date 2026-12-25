package httpapi

import (
	"encoding/csv"
	"fmt"
	"net/http"
)

func (h *handler) dataQuality(w http.ResponseWriter, r *http.Request) {
	report, err := h.service.DataQuality(r.Context(), actorFromContext(r.Context()), r.URL.Query().Get("branch_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (h *handler) exportDataset(w http.ResponseWriter, r *http.Request) {
	dataset := r.URL.Query().Get("dataset")
	header, rows, err := h.service.ExportDataset(r.Context(), actorFromContext(r.Context()), dataset, r.URL.Query().Get("branch_id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="gymops-%s.csv"`, dataset))
	writer := csv.NewWriter(w)
	_ = writer.Write(header)
	_ = writer.WriteAll(rows)
	writer.Flush()
	h.logger.Info("dataset exported", "actor", actorID(r), "dataset", dataset, "rows", len(rows))
}
