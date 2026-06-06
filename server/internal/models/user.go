package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey" json:"id"`
	DisplayName string    `gorm:"column:display_name;not null" json:"displayName"`
	Profile     string    `gorm:"not null" json:"profile"`
	Initials    string    `gorm:"not null;default:''" json:"initials"`
	AvatarColor string    `gorm:"column:avatar_color;not null;default:'#7F77DD'" json:"avatarColor"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

func (User) TableName() string { return "users" }
