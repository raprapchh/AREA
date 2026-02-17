package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Action struct {
	ID          uuid.UUID       `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	ServiceID   uuid.UUID       `json:"service_id" gorm:"type:uuid;not null"`
	Name        string          `json:"name" gorm:"not null"`
	DisplayName string          `json:"display_name" gorm:"not null"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters" gorm:"type:json"`
	IsActive    bool            `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Service Service `json:"service,omitempty" gorm:"foreignKey:ServiceID"`
	Areas   []Area  `json:"areas,omitempty" gorm:"foreignKey:ActionID"`
}

type Reaction struct {
	ID          uuid.UUID       `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	ServiceID   uuid.UUID       `json:"service_id" gorm:"type:uuid;not null"`
	Name        string          `json:"name" gorm:"not null"`
	DisplayName string          `json:"display_name" gorm:"not null"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters" gorm:"type:json"`
	IsActive    bool            `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Service Service `json:"service,omitempty" gorm:"foreignKey:ServiceID"`
	Areas   []Area  `json:"areas,omitempty" gorm:"foreignKey:ReactionID"`
}
