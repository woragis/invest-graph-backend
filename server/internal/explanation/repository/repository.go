package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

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

func (r *Repository) Create(ctx context.Context, job *models.ExplanationJob) error {
	if job.ID == uuid.Nil {
		job.ID = uuid.New()
	}
	if job.Status == "" {
		job.Status = "pending"
	}
	if err := r.db.WithContext(ctx).Create(job).Error; err != nil {
		return fmt.Errorf("explanation job create: %w", err)
	}
	return nil
}

func (r *Repository) FindByID(ctx context.Context, id uuid.UUID) (*models.ExplanationJob, error) {
	var job models.ExplanationJob
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&job).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, gorm.ErrRecordNotFound
		}
		return nil, fmt.Errorf("explanation job find: %w", err)
	}
	return &job, nil
}

func (r *Repository) MarkRunning(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Model(&models.ExplanationJob{}).
		Where("id = ? AND status = ?", id, "pending").
		Update("status", "running").Error
}

func (r *Repository) MarkCompleted(ctx context.Context, id uuid.UUID, narrative, model string, tokens int) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.ExplanationJob{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":       "completed",
			"narrative":    narrative,
			"model":        model,
			"tokens_used":  tokens,
			"finished_at":  now,
			"error_message": nil,
		}).Error
}

func (r *Repository) MarkFailed(ctx context.Context, id uuid.UUID, msg string) error {
	now := time.Now()
	return r.db.WithContext(ctx).Model(&models.ExplanationJob{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"status":        "failed",
			"error_message": msg,
			"finished_at":   now,
		}).Error
}
