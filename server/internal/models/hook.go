package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Hook struct {
    ID          uuid.UUID       `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
    AreaID      uuid.UUID       `json:"area_id" gorm:"type:uuid;not null"`
    Type        string          `json:"type" gorm:"not null"` 
    Params      json.RawMessage `json:"params" gorm:"type:json"`
    ReactionParams json.RawMessage `json:"reaction_params" gorm:"type:json"`
    State       json.RawMessage `json:"state" gorm:"type:json"`
    IsActive    bool            `json:"is_active" gorm:"default:true"`
    LastCheck   time.Time       `json:"last_check"`
    LastChecked *time.Time      `json:"last_checked,omitempty"`
    NextCheck   time.Time       `json:"next_check"`
    CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`

	Area Area `json:"area,omitempty" gorm:"foreignKey:AreaID"`
}

type HookExecution struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	HookID    uuid.UUID `json:"hook_id" gorm:"type:uuid;not null"`
	Status    string    `json:"status" gorm:"not null"` 
	Message   string    `json:"message"`
	Error     string    `json:"error"`
	ExecutedAt time.Time `json:"executed_at"`
	CreatedAt time.Time `json:"created_at"`

	Hook Hook `json:"hook,omitempty" gorm:"foreignKey:HookID"`
}

func (HookExecution) TableName() string {
	return "hook_executions"
}
