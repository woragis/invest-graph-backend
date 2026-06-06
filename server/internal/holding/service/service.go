package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	assetrepo "github.com/unipe/invest-graph/backend/server/internal/asset/repository"
	"github.com/unipe/invest-graph/backend/server/internal/holding/repository"
	userrepo "github.com/unipe/invest-graph/backend/server/internal/user/repository"
	"gorm.io/gorm"
)

type Service struct {
	holdings *repository.Repository
	users    *userrepo.Repository
	assets   *assetrepo.Repository
}

func New(holdings *repository.Repository, users *userrepo.Repository, assets *assetrepo.Repository) *Service {
	return &Service{holdings: holdings, users: users, assets: assets}
}

type HoldingsResponse struct {
	UserID   uuid.UUID              `json:"userId"`
	Holdings []repository.HoldingRow `json:"holdings"`
}

func (s *Service) GetByUserID(ctx context.Context, userID uuid.UUID) (*HoldingsResponse, error) {
	if _, err := s.users.FindByID(ctx, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound(apperrors.CodeHoldingGetV1ServiceUserNotFound, apperrors.MsgHoldingGetV1ServiceUserNotFound)
		}
		return nil, apperrors.InternalCause(apperrors.CodeHoldingGetV1ServiceLoadFailed, apperrors.MsgHoldingGetV1ServiceLoadFailed, err)
	}
	rows, err := s.holdings.ListByUserID(ctx, userID)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeHoldingGetV1ServiceLoadFailed, apperrors.MsgHoldingGetV1ServiceLoadFailed, err)
	}
	return &HoldingsResponse{UserID: userID, Holdings: rows}, nil
}

func (s *Service) ReplaceTickers(ctx context.Context, userID uuid.UUID, tickers []string) (*HoldingsResponse, error) {
	if _, err := s.users.FindByID(ctx, userID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound(apperrors.CodeHoldingPutV1ServiceUserNotFound, apperrors.MsgHoldingPutV1ServiceUserNotFound)
		}
		return nil, apperrors.InternalCause(apperrors.CodeHoldingPutV1ServiceLoadFailed, apperrors.MsgHoldingPutV1ServiceLoadFailed, err)
	}
	seen := make(map[string]struct{}, len(tickers))
	var assetIDs []uuid.UUID
	for _, t := range tickers {
		a, err := s.assets.FindByTicker(ctx, t)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, apperrors.NotFound(apperrors.CodeHoldingPutV1ServiceAssetNotFound, apperrors.MsgHoldingPutV1ServiceAssetNotFound)
			}
			return nil, apperrors.InternalCause(apperrors.CodeHoldingPutV1ServiceLoadFailed, apperrors.MsgHoldingPutV1ServiceLoadFailed, err)
		}
		key := a.Ticker
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		assetIDs = append(assetIDs, a.ID)
	}
	if err := s.holdings.ReplaceForUser(ctx, userID, assetIDs); err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeHoldingPutV1ServiceReplaceFailed, apperrors.MsgHoldingPutV1ServiceReplaceFailed, err)
	}
	return s.GetByUserID(ctx, userID)
}

func (s *Service) Repo() *repository.Repository { return s.holdings }
