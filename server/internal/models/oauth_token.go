package models

import (
	"time"

	"github.com/google/uuid"
	"golang.org/x/oauth2"
)

type OAuthToken struct {
	ID            uuid.UUID `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	UserID        uuid.UUID `json:"user_id" gorm:"type:uuid;not null"`
	ServiceName   string    `json:"service_name" gorm:"not null"` 
	AccessToken   string    `json:"access_token" gorm:"not null"`
	RefreshToken  string    `json:"refresh_token"`
	TokenType     string    `json:"token_type"`
	ExpiresAt     *time.Time `json:"expires_at"`
	Scope         string    `json:"scope"`
	IsActive      bool      `json:"is_active" gorm:"default:true"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

func (OAuthToken) TableName() string {
	return "oauth_tokens"
}

func (ot *OAuthToken) ToOAuth2Token() *oauth2.Token {
	token := &oauth2.Token{
		AccessToken:  ot.AccessToken,
		RefreshToken: ot.RefreshToken,
		TokenType:    ot.TokenType,
	}
	
	if ot.ExpiresAt != nil {
		token.Expiry = *ot.ExpiresAt
	}
	
	return token
}

func FromOAuth2Token(userID uuid.UUID, serviceName string, token *oauth2.Token) *OAuthToken {
	oauthToken := &OAuthToken{
		UserID:       userID,
		ServiceName:  serviceName,
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		TokenType:    token.TokenType,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	
	if !token.Expiry.IsZero() {
		oauthToken.ExpiresAt = &token.Expiry
	}
	
	return oauthToken
}

func (ot *OAuthToken) IsExpired() bool {
	if ot.ExpiresAt == nil {
		return false
	}
	return time.Now().After(*ot.ExpiresAt)
}

func (ot *OAuthToken) NeedsRefresh() bool {
	if ot.ExpiresAt == nil || ot.RefreshToken == "" {
		return false
	}
	return time.Now().After(ot.ExpiresAt.Add(-5 * time.Minute))
}

func (ot *OAuthToken) UpdateFromOAuth2Token(token *oauth2.Token) {
	ot.AccessToken = token.AccessToken
	if token.RefreshToken != "" {
		ot.RefreshToken = token.RefreshToken
	}
	ot.TokenType = token.TokenType
	ot.UpdatedAt = time.Now()
	
	if !token.Expiry.IsZero() {
		ot.ExpiresAt = &token.Expiry
	}
}
