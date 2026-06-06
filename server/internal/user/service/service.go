package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	holdingrepo "github.com/unipe/invest-graph/backend/server/internal/holding/repository"
	"github.com/unipe/invest-graph/backend/server/internal/models"
	"github.com/unipe/invest-graph/backend/server/internal/user/repository"
	"gorm.io/gorm"
)

var validProfiles = map[string]struct{}{
	"conservador": {}, "moderado": {}, "arrojado": {},
}

type Service struct {
	users    *repository.Repository
	holdings *holdingrepo.Repository
}

func New(users *repository.Repository, holdings *holdingrepo.Repository) *Service {
	return &Service{users: users, holdings: holdings}
}

type CreateInput struct {
	DisplayName string
	Profile     string
	Initials    string
	AvatarColor string
}

type PatchInput struct {
	DisplayName *string
	Profile     *string
	Initials    *string
	AvatarColor *string
}

type ListItem struct {
	models.User
	HoldingCount int `json:"holdingCount"`
}

type ListResult struct {
	Items  []ListItem
	Total  int64
	Limit  int
	Offset int
}

type UserDetail struct {
	models.User
	Holdings []holdingrepo.HoldingRow `json:"holdings"`
}

func (s *Service) GetByID(ctx context.Context, id uuid.UUID) (*UserDetail, error) {
	u, err := s.users.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound(apperrors.CodeUserGetV1ServiceNotFound, apperrors.MsgUserGetV1ServiceNotFound)
		}
		return nil, apperrors.InternalCause(apperrors.CodeUserGetV1ServiceLoadFailed, apperrors.MsgUserGetV1ServiceLoadFailed, err)
	}
	rows, err := s.holdings.ListByUserID(ctx, id)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeUserGetV1ServiceHoldingsFailed, apperrors.MsgUserGetV1ServiceHoldingsFailed, err)
	}
	return &UserDetail{User: *u, Holdings: rows}, nil
}

func (s *Service) List(ctx context.Context, profile string, limit, offset int) (*ListResult, error) {
	if profile != "" {
		if _, ok := validProfiles[profile]; !ok {
			return nil, apperrors.Invalid(apperrors.CodeUserListV1ServiceProfileInvalid, apperrors.MsgUserListV1ServiceProfileInvalid)
		}
	}
	users, total, err := s.users.List(ctx, profile, limit, offset)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeUserListV1ServiceLoadFailed, apperrors.MsgUserListV1ServiceLoadFailed, err)
	}
	counts, err := s.holdings.CountByUserIDs(ctx)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeUserListV1ServiceHoldingsFailed, apperrors.MsgUserListV1ServiceHoldingsFailed, err)
	}
	items := make([]ListItem, len(users))
	for i, u := range users {
		items[i] = ListItem{User: u, HoldingCount: counts[u.ID]}
	}
	return &ListResult{Items: items, Total: total, Limit: limit, Offset: offset}, nil
}

func (s *Service) Create(ctx context.Context, in CreateInput) (*models.User, error) {
	name := strings.TrimSpace(in.DisplayName)
	profile := strings.TrimSpace(in.Profile)
	if name == "" {
		return nil, apperrors.Invalid(apperrors.CodeUserPostV1ServiceNameEmpty, apperrors.MsgUserPostV1ServiceNameEmpty)
	}
	if _, ok := validProfiles[profile]; !ok {
		return nil, apperrors.Invalid(apperrors.CodeUserPostV1ServiceProfileInvalid, apperrors.MsgUserPostV1ServiceProfileInvalid)
	}
	initials := strings.TrimSpace(in.Initials)
	if initials == "" {
		parts := strings.Fields(name)
		if len(parts) >= 2 {
			initials = strings.ToUpper(string([]rune(parts[0])[0:1]) + string([]rune(parts[len(parts)-1])[0:1]))
		} else if len(name) >= 2 {
			initials = strings.ToUpper(name[:2])
		}
	}
	color := strings.TrimSpace(in.AvatarColor)
	if color == "" {
		color = "#7F77DD"
	}
	u := &models.User{
		ID:          uuid.New(),
		DisplayName: name,
		Profile:     profile,
		Initials:    initials,
		AvatarColor: color,
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeUserPostV1ServiceCreateFailed, apperrors.MsgUserPostV1ServiceCreateFailed, err)
	}
	return u, nil
}

func (s *Service) Patch(ctx context.Context, id uuid.UUID, in PatchInput) (*models.User, error) {
	fields := map[string]any{}
	if in.DisplayName != nil {
		v := strings.TrimSpace(*in.DisplayName)
		if v == "" {
			return nil, apperrors.Invalid(apperrors.CodeUserPatchV1ServiceNameEmpty, apperrors.MsgUserPatchV1ServiceNameEmpty)
		}
		fields["display_name"] = v
	}
	if in.Profile != nil {
		v := strings.TrimSpace(*in.Profile)
		if _, ok := validProfiles[v]; !ok {
			return nil, apperrors.Invalid(apperrors.CodeUserPatchV1ServiceProfileInvalid, apperrors.MsgUserPatchV1ServiceProfileInvalid)
		}
		fields["profile"] = v
	}
	if in.Initials != nil {
		fields["initials"] = strings.TrimSpace(*in.Initials)
	}
	if in.AvatarColor != nil {
		fields["avatar_color"] = strings.TrimSpace(*in.AvatarColor)
	}
	if len(fields) == 0 {
		return s.users.FindByID(ctx, id)
	}
	if err := s.users.Update(ctx, id, fields); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound(apperrors.CodeUserPatchV1ServiceNotFound, apperrors.MsgUserPatchV1ServiceNotFound)
		}
		return nil, apperrors.InternalCause(apperrors.CodeUserPatchV1ServiceUpdateFailed, apperrors.MsgUserPatchV1ServiceUpdateFailed, err)
	}
	u, err := s.users.FindByID(ctx, id)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeUserPatchV1ServiceLoadFailed, apperrors.MsgUserPatchV1ServiceLoadFailed, err)
	}
	return u, nil
}

func (s *Service) Repo() *repository.Repository { return s.users }
