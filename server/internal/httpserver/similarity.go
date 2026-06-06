package httpserver

import (
	"encoding/json"
	"net/http"

	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	simsvc "github.com/unipe/invest-graph/backend/server/internal/similarity/service"
)

type similarityHandler struct {
	svc *simsvc.Service
}

func newSimilarityHandler(svc *simsvc.Service) *similarityHandler {
	return &similarityHandler{svc: svc}
}

func (h *similarityHandler) getByUserID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	out, err := h.svc.GetForUser(r.Context(), id, queryInt(r, "k", 0), queryFloat(r, "minSimilarity", 0))
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}
