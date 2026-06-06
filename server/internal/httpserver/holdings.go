package httpserver

import (
	"encoding/json"
	"net/http"

	holdingsvc "github.com/unipe/invest-graph/backend/server/internal/holding/service"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
)

type holdingHandler struct {
	svc *holdingsvc.Service
}

func newHoldingHandler(svc *holdingsvc.Service) *holdingHandler {
	return &holdingHandler{svc: svc}
}

func (h *holdingHandler) getByUserID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	out, err := h.svc.GetByUserID(r.Context(), id)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}

type putHoldingsBody struct {
	Tickers []string `json:"tickers"`
}

func (h *holdingHandler) replaceByUserID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	var body putHoldingsBody
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		apperrors.WriteError(w, apperrors.InvalidCause(apperrors.CodeHoldingPutV1HandlerBodyInvalid, apperrors.MsgHoldingPutV1HandlerBodyInvalid, err))
		return
	}
	out, err := h.svc.ReplaceTickers(r.Context(), id, body.Tickers)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}
