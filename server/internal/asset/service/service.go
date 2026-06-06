package service

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/apperrors"
	"github.com/unipe/invest-graph/backend/server/internal/asset/repository"
	"github.com/unipe/invest-graph/backend/server/internal/models"
	"gorm.io/gorm"
)

var validAssetTypes = map[string]struct{}{
	"acao": {}, "fii": {}, "renda_fixa": {}, "etf": {},
}

var validRiskLevels = map[string]struct{}{
	"baixo": {}, "médio": {}, "alto": {},
}

type Service struct {
	repo *repository.Repository
}

func New(repo *repository.Repository) *Service {
	return &Service{repo: repo}
}

type CreateInput struct {
	Ticker     string
	Name       string
	AssetType  string
	Sector     string
	RiskLevel  string
	YieldLabel string
}

type ListResult struct {
	Items  []models.Asset
	Total  int64
	Limit  int
	Offset int
}

func (s *Service) GetByTicker(ctx context.Context, ticker string) (*models.Asset, error) {
	t := strings.TrimSpace(ticker)
	if t == "" {
		return nil, apperrors.Invalid(apperrors.CodeAssetGetV1ServiceTickerEmpty, apperrors.MsgAssetGetV1ServiceTickerEmpty)
	}
	a, err := s.repo.FindByTicker(ctx, t)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperrors.NotFound(apperrors.CodeAssetGetV1ServiceNotFound, apperrors.MsgAssetGetV1ServiceNotFound)
		}
		return nil, apperrors.InternalCause(apperrors.CodeAssetGetV1ServiceLoadFailed, apperrors.MsgAssetGetV1ServiceLoadFailed, err)
	}
	return a, nil
}

func (s *Service) List(ctx context.Context, assetType, q string, limit, offset int) (*ListResult, error) {
	if assetType != "" {
		if _, ok := validAssetTypes[assetType]; !ok {
			return nil, apperrors.Invalid(apperrors.CodeAssetListV1ServiceTypeInvalid, apperrors.MsgAssetListV1ServiceTypeInvalid)
		}
	}
	items, total, err := s.repo.List(ctx, assetType, q, limit, offset)
	if err != nil {
		return nil, apperrors.InternalCause(apperrors.CodeAssetListV1ServiceLoadFailed, apperrors.MsgAssetListV1ServiceLoadFailed, err)
	}
	return &ListResult{Items: items, Total: total, Limit: limit, Offset: offset}, nil
}

func (s *Service) Create(ctx context.Context, in CreateInput) (*models.Asset, error) {
	ticker := strings.ToUpper(strings.TrimSpace(in.Ticker))
	name := strings.TrimSpace(in.Name)
	assetType := strings.TrimSpace(in.AssetType)
	if ticker == "" {
		return nil, apperrors.Invalid(apperrors.CodeAssetPostV1ServiceTickerEmpty, apperrors.MsgAssetPostV1ServiceTickerEmpty)
	}
	if name == "" {
		return nil, apperrors.Invalid(apperrors.CodeAssetPostV1ServiceNameEmpty, apperrors.MsgAssetPostV1ServiceNameEmpty)
	}
	if _, ok := validAssetTypes[assetType]; !ok {
		return nil, apperrors.Invalid(apperrors.CodeAssetPostV1ServiceTypeInvalid, apperrors.MsgAssetPostV1ServiceTypeInvalid)
	}
	risk := strings.TrimSpace(in.RiskLevel)
	if risk == "" {
		risk = "médio"
	}
	if _, ok := validRiskLevels[risk]; !ok {
		return nil, apperrors.Invalid(apperrors.CodeAssetPostV1ServiceRiskInvalid, apperrors.MsgAssetPostV1ServiceRiskInvalid)
	}
	yield := strings.TrimSpace(in.YieldLabel)
	if yield == "" {
		yield = "—"
	}
	a := &models.Asset{
		ID:         uuid.New(),
		Ticker:     ticker,
		Name:       name,
		AssetType:  assetType,
		Sector:     strings.TrimSpace(in.Sector),
		RiskLevel:  risk,
		YieldLabel: yield,
	}
	if err := s.repo.Create(ctx, a); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate") || strings.Contains(strings.ToLower(err.Error()), "unique") {
			return nil, apperrors.ConflictErr(apperrors.CodeAssetPostV1ServiceTickerConflict, apperrors.MsgAssetPostV1ServiceTickerConflict)
		}
		return nil, apperrors.InternalCause(apperrors.CodeAssetPostV1ServiceCreateFailed, apperrors.MsgAssetPostV1ServiceCreateFailed, err)
	}
	return a, nil
}

func (s *Service) FindByTicker(ctx context.Context, ticker string) (*models.Asset, error) {
	return s.GetByTicker(ctx, ticker)
}
