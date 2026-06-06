package httpserver

import (
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	"github.com/unipe/invest-graph/backend/server/internal/listquery"
	usersvc "github.com/unipe/invest-graph/backend/server/internal/user/service"
)

type userHandler struct {
	svc *usersvc.Service
}

func newUserHandler(svc *usersvc.Service) *userHandler {
	return &userHandler{svc: svc}
}

func (h *userHandler) list(w http.ResponseWriter, r *http.Request) {
	page := listquery.ParsePage(r)
	out, err := h.svc.List(r.Context(), r.URL.Query().Get("profile"), page.Limit, page.Offset)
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

func (h *userHandler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	out, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(out)
}

type postUserBody struct {
	DisplayName string `json:"displayName"`
	Profile     string `json:"profile"`
	Initials    string `json:"initials"`
	AvatarColor string `json:"avatarColor"`
}

func (h *userHandler) create(w http.ResponseWriter, r *http.Request) {
	var body postUserBody
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		apperrors.WriteError(w, apperrors.InvalidCause(apperrors.CodeUserPostV1HandlerBodyInvalid, apperrors.MsgUserPostV1HandlerBodyInvalid, err))
		return
	}
	u, err := h.svc.Create(r.Context(), usersvc.CreateInput{
		DisplayName: body.DisplayName,
		Profile:     body.Profile,
		Initials:    body.Initials,
		AvatarColor: body.AvatarColor,
	})
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(u)
}

type patchUserBody struct {
	DisplayName *string `json:"displayName"`
	Profile     *string `json:"profile"`
	Initials    *string `json:"initials"`
	AvatarColor *string `json:"avatarColor"`
}

func (h *userHandler) patchByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUUIDParam(r, "id")
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	var body patchUserBody
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&body); err != nil {
		apperrors.WriteError(w, apperrors.InvalidCause(apperrors.CodeUserPatchV1HandlerBodyInvalid, apperrors.MsgUserPatchV1HandlerBodyInvalid, err))
		return
	}
	u, err := h.svc.Patch(r.Context(), id, usersvc.PatchInput{
		DisplayName: body.DisplayName,
		Profile:     body.Profile,
		Initials:    body.Initials,
		AvatarColor: body.AvatarColor,
	})
	if err != nil {
		apperrors.WriteError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(u)
}

func parseUUIDParam(r *http.Request, name string) (uuid.UUID, error) {
	idStr := r.PathValue(name)
	id, err := uuid.Parse(idStr)
	if err != nil || id == uuid.Nil {
		return uuid.Nil, apperrors.Invalid(apperrors.CodeHandlerPathIDInvalid, apperrors.MsgHandlerPathIDInvalid)
	}
	return id, nil
}
