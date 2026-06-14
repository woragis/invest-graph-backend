package httpserver

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	pathsvc "github.com/unipe/invest-graph/backend/server/internal/path/service"
)

type pathHandler struct {
	svc *pathsvc.Service
}

func newPathHandler(svc *pathsvc.Service) *pathHandler {
	return &pathHandler{svc: svc}
}

type pathRequestBody struct {
	Algorithm     string  `json:"algorithm"`
	TargetTicker  string  `json:"targetTicker"`
	TargetAssetID string  `json:"targetAssetId"`
	MaxHops       int     `json:"maxHops"`
	IncludeSteps  bool    `json:"includeSteps"`
	MinSimilarity float64 `json:"minSimilarity"`
}

func (h *pathHandler) find(w http.ResponseWriter, r *http.Request) {
	userID, err := parseUUIDParam(r, "id")
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	var body pathRequestBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		apperrors.WriteError(w, apperrors.Invalid(apperrors.CodePathPostV1HandlerBodyInvalid, apperrors.MsgPathPostV1HandlerBodyInvalid))
		return
	}

	var targetAsset uuid.UUID
	if strings.TrimSpace(body.TargetAssetID) != "" {
		targetAsset, err = uuid.Parse(body.TargetAssetID)
		if err != nil {
			apperrors.WriteError(w, apperrors.Invalid(apperrors.CodePathPostV1HandlerAssetIDInvalid, apperrors.MsgPathPostV1HandlerAssetIDInvalid))
			return
		}
	}

	out, err := h.svc.Find(r.Context(), userID, pathsvc.Request{
		Algorithm:    body.Algorithm,
		TargetTicker: body.TargetTicker,
		TargetAsset:  targetAsset,
		MaxHops:      body.MaxHops,
		IncludeSteps: body.IncludeSteps,
		MinSim:       body.MinSimilarity,
	})
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}
