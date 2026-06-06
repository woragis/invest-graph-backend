package models

import (
	"time"

	"github.com/google/uuid"
)

type Holding struct {
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey" json:"userId"`
	AssetID   uuid.UUID `gorm:"type:uuid;primaryKey" json:"assetId"`
	CreatedAt time.Time `json:"createdAt"`
}

func (Holding) TableName() string { return "holdings" }
