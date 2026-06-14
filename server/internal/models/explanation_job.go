package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type ExplanationJob struct {
	ID            uuid.UUID      `gorm:"type:uuid;primaryKey" json:"id"`
	UserID        uuid.UUID      `gorm:"type:uuid;not null;index" json:"userId"`
	AssetID       uuid.UUID      `gorm:"type:uuid;not null" json:"assetId"`
	Status        string         `gorm:"not null;default:pending" json:"status"`
	InputSnapshot json.RawMessage `gorm:"type:jsonb;not null" json:"inputSnapshot"`
	Narrative     *string        `json:"narrative,omitempty"`
	Model         *string        `json:"model,omitempty"`
	TokensUsed    *int           `json:"tokensUsed,omitempty"`
	ErrorMessage  *string        `json:"errorMessage,omitempty"`
	CreatedAt     time.Time      `json:"createdAt"`
	FinishedAt    *time.Time     `json:"finishedAt,omitempty"`
}

func (ExplanationJob) TableName() string { return "explanation_jobs" }
