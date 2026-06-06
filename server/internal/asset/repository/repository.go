package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/unipe/invest-graph/backend/server/internal/models"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (*models.Asset, error) {
	var a models.Asset
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&a).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, fmt.Errorf("asset find by id: %w", err)
	}
	return &a, nil
}

func (r *Repository) FindByTicker(ctx context.Context, ticker string) (*models.Asset, error) {
	var a models.Asset
	err := r.db.WithContext(ctx).Where("UPPER(ticker) = ?", strings.ToUpper(strings.TrimSpace(ticker))).First(&a).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, fmt.Errorf("asset find by ticker: %w", err)
	}
	return &a, nil
}

func (r *Repository) List(ctx context.Context, assetType, q string, limit, offset int) ([]models.Asset, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Asset{})
	if assetType != "" {
		query = query.Where("asset_type = ?", assetType)
	}
	if pattern := ilikePattern(q); pattern != "" {
		query = query.Where("ticker ILIKE ? OR name ILIKE ?", pattern, pattern)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("asset count: %w", err)
	}
	var out []models.Asset
	if err := query.Order("ticker ASC").Limit(limit).Offset(offset).Find(&out).Error; err != nil {
		return nil, 0, fmt.Errorf("asset list: %w", err)
	}
	return out, total, nil
}

func (r *Repository) Create(ctx context.Context, a *models.Asset) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	if err := r.db.WithContext(ctx).Create(a).Error; err != nil {
		return fmt.Errorf("asset create: %w", err)
	}
	return nil
}

func ilikePattern(q string) string {
	q = strings.TrimSpace(q)
	if q == "" {
		return ""
	}
	var b strings.Builder
	b.WriteByte('%')
	for _, r := range q {
		switch r {
		case '%', '_', '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('%')
	return b.String()
}
