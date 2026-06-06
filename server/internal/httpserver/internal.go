package httpserver

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	seedsvc "github.com/unipe/invest-graph/backend/server/internal/seed/service"
)

type internalHandler struct {
	secret string
	seed   *seedsvc.Service
}

func newInternalHandler(secret string, seed *seedsvc.Service) *internalHandler {
	return &internalHandler{secret: strings.TrimSpace(secret), seed: seed}
}

func (h *internalHandler) requireToken(r *http.Request) error {
	if h.secret == "" {
		return apperrors.Forbidden(apperrors.CodeInternalV1HandlerDisabled, apperrors.MsgInternalV1HandlerDisabled)
	}
	if strings.TrimSpace(r.Header.Get("X-Internal-Token")) != h.secret {
		return apperrors.Unauthorized(apperrors.CodeInternalV1HandlerTokenInvalid, apperrors.MsgInternalV1HandlerTokenInvalid)
	}
	return nil
}

func (h *internalHandler) seedDemo(w http.ResponseWriter, r *http.Request) {
	if err := h.requireToken(r); err != nil {
		apperrors.WriteError(w, err)
		return
	}
	out, err := h.seed.SeedDemo(r.Context())
	if err != nil {
		apperrors.WriteError(w, apperrors.InternalCause(apperrors.CodeInternalSeedV1ServiceFailed, apperrors.MsgInternalSeedV1ServiceFailed, err))
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}
