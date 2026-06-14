package httpserver

import (
	"encoding/json"
	"net/http"

	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	clustersvc "github.com/unipe/invest-graph/backend/server/internal/cluster/service"
)

type clusterHandler struct {
	svc *clustersvc.Service
}

func newClusterHandler(svc *clustersvc.Service) *clusterHandler {
	return &clusterHandler{svc: svc}
}

func (h *clusterHandler) list(w http.ResponseWriter, r *http.Request) {
	threshold := queryFloat(r, "threshold", 0)
	out, err := h.svc.Compute(r.Context(), threshold)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}

func (h *clusterHandler) getByUserID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	threshold := queryFloat(r, "threshold", 0)
	out, err := h.svc.GetUserCluster(r.Context(), id, threshold)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}
