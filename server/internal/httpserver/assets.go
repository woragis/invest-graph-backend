package httpserver

import (
	"encoding/json"
	"net/http"

	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	assetsvc "github.com/unipe/invest-graph/backend/server/internal/asset/service"
	"github.com/unipe/invest-graph/backend/server/internal/listquery"
)

type assetHandler struct {
	svc *assetsvc.Service
}

func newAssetHandler(svc *assetsvc.Service) *assetHandler {
	return &assetHandler{svc: svc}
}

func (h *assetHandler) list(w http.ResponseWriter, r *http.Request) {
	page := listquery.ParsePage(r)
	out, err := h.svc.List(r.Context(), r.URL.Query().Get("assetType"), listquery.SearchTerm(r), page.Limit, page.Offset)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"items":  out.Items,
		"total":  out.Total,
		"limit":  out.Limit,
		"offset": out.Offset,
	})
}

func (h *assetHandler) getByTicker(w http.ResponseWriter, r *http.Request) {
	a, err := h.svc.GetByTicker(r.Context(), r.PathValue("ticker"))
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(a)
}

type postAssetBody struct {
	Ticker     string `json:"ticker"`
	Name       string `json:"name"`
	AssetType  string `json:"assetType"`
	Sector     string `json:"sector"`
	RiskLevel  string `json:"riskLevel"`
	YieldLabel string `json:"yieldLabel"`
}

func (h *assetHandler) create(w http.ResponseWriter, r *http.Request) {
	var body postAssetBody
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		apperrors.WriteError(w, apperrors.InvalidCause(apperrors.CodeAssetPostV1HandlerBodyInvalid, apperrors.MsgAssetPostV1HandlerBodyInvalid, err))
		return
	}
	a, err := h.svc.Create(r.Context(), assetsvc.CreateInput{
		Ticker:     body.Ticker,
		Name:       body.Name,
		AssetType:  body.AssetType,
		Sector:     body.Sector,
		RiskLevel:  body.RiskLevel,
		YieldLabel: body.YieldLabel,
	})
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(a)
}
