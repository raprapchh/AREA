package models

import (
	"time"

	"github.com/google/uuid"
)

type Area struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID      uuid.UUID `json:"user_id" gorm:"type:uuid;not null"`
	ActionID    uuid.UUID `json:"action_id" gorm:"type:uuid;not null"`
	ReactionID  uuid.UUID `json:"reaction_id" gorm:"type:uuid;not null"`
	Name        string    `json:"name" gorm:"not null"`
	Description string    `json:"description"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	IsFavorite  bool      `json:"is_favorite" gorm:"default:false"`
	LastTriggered *time.Time `json:"last_triggered"`
	TriggerCount  int64    `json:"trigger_count" gorm:"default:0"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User     User     `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Action   Action   `json:"action,omitempty" gorm:"foreignKey:ActionID"`
	Reaction Reaction `json:"reaction,omitempty" gorm:"foreignKey:ReactionID"`
}

type AreaExecution struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	AreaID    uuid.UUID `json:"area_id" gorm:"type:uuid;not null"`
	Status    string    `json:"status" gorm:"not null"` 
	Message   string    `json:"message"`
	Error     string    `json:"error"`
	ExecutedAt time.Time `json:"executed_at"`
	CreatedAt time.Time `json:"created_at"`

	Area Area `json:"area,omitempty" gorm:"foreignKey:AreaID"`
}

func (AreaExecution) TableName() string {
	return "area_executions"
}
