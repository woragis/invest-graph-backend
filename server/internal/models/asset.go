package models

import (
	"time"

	"github.com/google/uuid"
)

type Asset struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	Ticker     string    `gorm:"not null;uniqueIndex" json:"ticker"`
	Name       string    `gorm:"not null" json:"name"`
	AssetType  string    `gorm:"column:asset_type;not null" json:"assetType"`
	Sector     string    `gorm:"not null;default:''" json:"sector"`
	RiskLevel  string    `gorm:"column:risk_level;not null;default:'médio'" json:"riskLevel"`
	YieldLabel string    `gorm:"column:yield_label;not null;default:'—'" json:"yieldLabel"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func (Asset) TableName() string { return "assets" }
