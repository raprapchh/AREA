package models

import (
	"time"

	"github.com/google/uuid"
)

type Service struct {
	ID          uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Name        string    `json:"name" gorm:"uniqueIndex;not null"`
	DisplayName string    `json:"display_name" gorm:"not null"`
	Description string    `json:"description"`
	IconURL     string    `json:"icon_url"`
	IsActive    bool      `json:"is_active" gorm:"default:true"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Actions    []Action    `json:"actions,omitempty" gorm:"foreignKey:ServiceID"`
	Reactions  []Reaction  `json:"reactions,omitempty" gorm:"foreignKey:ServiceID"`
	UserServices []UserService `json:"user_services,omitempty" gorm:"foreignKey:ServiceID"`
}

type UserService struct {
	ID        uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID    uuid.UUID `json:"user_id" gorm:"type:uuid;not null"`
	ServiceID uuid.UUID `json:"service_id" gorm:"type:uuid;not null"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User    User    `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Service Service `json:"service,omitempty" gorm:"foreignKey:ServiceID"`
}

func (UserService) TableName() string {
	return "user_services"
}
