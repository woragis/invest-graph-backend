package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/models"
	"gorm.io/gorm"
)

type HoldingRow struct {
	Ticker     string
	Name       string
	AssetType  string
	RiskLevel  string
	YieldLabel string
	AssetID    uuid.UUID
}

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) ListByUserID(ctx context.Context, userID uuid.UUID) ([]HoldingRow, error) {
	var rows []HoldingRow
	err := r.db.WithContext(ctx).
		Table("holdings h").
		Select("a.ticker, a.name, a.asset_type, a.risk_level, a.yield_label, a.id as asset_id").
		Joins("JOIN assets a ON a.id = h.asset_id").
		Where("h.user_id = ?", userID).
		Order("a.ticker ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("holding list by user: %w", err)
	}
	return rows, nil
}

func (r *Repository) ListTickersByUserID(ctx context.Context, userID uuid.UUID) ([]string, error) {
	var tickers []string
	err := r.db.WithContext(ctx).
		Table("holdings h").
		Select("a.ticker").
		Joins("JOIN assets a ON a.id = h.asset_id").
		Where("h.user_id = ?", userID).
		Order("a.ticker ASC").
		Pluck("a.ticker", &tickers).Error
	if err != nil {
		return nil, fmt.Errorf("holding tickers by user: %w", err)
	}
	return tickers, nil
}

func (r *Repository) ReplaceForUser(ctx context.Context, userID uuid.UUID, assetIDs []uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&models.Holding{}).Error; err != nil {
			return fmt.Errorf("holding delete: %w", err)
		}
		for _, aid := range assetIDs {
			h := models.Holding{UserID: userID, AssetID: aid}
			if err := tx.Create(&h).Error; err != nil {
				return fmt.Errorf("holding create: %w", err)
			}
		}
		return nil
	})
}

func (r *Repository) CountByUserIDs(ctx context.Context) (map[uuid.UUID]int, error) {
	type row struct {
		UserID uuid.UUID
		Count  int
	}
	var rows []row
	if err := r.db.WithContext(ctx).
		Table("holdings").
		Select("user_id, COUNT(*) as count").
		Group("user_id").
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("holding count: %w", err)
	}
	out := make(map[uuid.UUID]int, len(rows))
	for _, r := range rows {
		out[r.UserID] = r.Count
	}
	return out, nil
}

func (r *Repository) AllUserAssetPairs(ctx context.Context) (map[uuid.UUID][]uuid.UUID, error) {
	var holdings []models.Holding
	if err := r.db.WithContext(ctx).Find(&holdings).Error; err != nil {
		return nil, fmt.Errorf("holding list all: %w", err)
	}
	out := make(map[uuid.UUID][]uuid.UUID)
	for _, h := range holdings {
		out[h.UserID] = append(out[h.UserID], h.AssetID)
	}
	return out, nil
}
