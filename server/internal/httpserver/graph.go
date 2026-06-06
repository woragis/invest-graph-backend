package httpserver

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	graphsvc "github.com/unipe/invest-graph/backend/server/internal/graph/service"
)

type graphHandler struct {
	svc *graphsvc.Service
}

func newGraphHandler(svc *graphsvc.Service) *graphHandler {
	return &graphHandler{svc: svc}
}

func (h *graphHandler) get(w http.ResponseWriter, r *http.Request) {
	opt := graphsvc.Options{
		IncludeAssets:     queryBool(r, "includeAssets", true),
		IncludeSimilarity: queryBool(r, "includeSimilarityEdges", true),
		SimilarityMin:     queryFloat(r, "similarityMin", 0),
	}
	if v := strings.TrimSpace(r.URL.Query().Get("selectedUserId")); v != "" {
		id, err := uuid.Parse(v)
		if err != nil || id == uuid.Nil {
			apperrors.WriteError(w, apperrors.Invalid(apperrors.CodeGraphGetV1HandlerUserIDInvalid, apperrors.MsgGraphGetV1HandlerUserIDInvalid))
			return
		}
		opt.SelectedUserID = &id
	}
	out, err := h.svc.Build(r.Context(), opt)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}

func queryBool(r *http.Request, key string, def bool) bool {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return def
	}
	return v == "1" || strings.EqualFold(v, "true")
}
