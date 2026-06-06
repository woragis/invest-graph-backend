package httpserver

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	recsvc "github.com/unipe/invest-graph/backend/server/internal/recommendation/service"
)

type recommendationHandler struct {
	svc *recsvc.Service
}

func newRecommendationHandler(svc *recsvc.Service) *recommendationHandler {
	return &recommendationHandler{svc: svc}
}

func (h *recommendationHandler) getByUserID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	params := recsvc.Params{
		K:             queryInt(r, "k", 0),
		Limit:         queryInt(r, "limit", 0),
		MinSimilarity: queryFloat(r, "minSimilarity", -1),
	}
	out, err := h.svc.GetForUser(r.Context(), id, params)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}

func queryInt(r *http.Request, key string, def int) int {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

func queryFloat(r *http.Request, key string, def float64) float64 {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return def
	}
	return n
}
