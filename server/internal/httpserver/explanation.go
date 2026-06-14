package httpserver

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	explsvc "github.com/unipe/invest-graph/backend/server/internal/explanation/service"
)

type explanationHandler struct {
	svc *explsvc.Service
}

func newExplanationHandler(svc *explsvc.Service) *explanationHandler {
	return &explanationHandler{svc: svc}
}

func (h *explanationHandler) explainRecommendation(w http.ResponseWriter, r *http.Request) {
	userID, err := parseUUIDParam(r, "id")
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	ticker := strings.ToUpper(strings.TrimSpace(r.PathValue("ticker")))
	if ticker == "" {
		apperrors.WriteError(w, apperrors.Invalid(apperrors.CodeExplanationPostV1ServiceTickerNotFound, apperrors.MsgExplanationPostV1ServiceTickerNotFound))
		return
	}
	out, err := h.svc.EnqueueExplain(r.Context(), userID, ticker)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(out)
}

func (h *explanationHandler) getJob(w http.ResponseWriter, r *http.Request) {
	jobID, err := parseUUIDParam(r, "jobId")
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	out, err := h.svc.GetJob(r.Context(), jobID)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}
