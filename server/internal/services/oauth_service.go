package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"area-server/internal/database"
	"area-server/internal/models"

	"github.com/google/uuid"
	"golang.org/x/oauth2"
)

type OAuthService struct{}

func NewOAuthService() *OAuthService {
	return &OAuthService{}
}

func (s *OAuthService) StoreToken(userID uuid.UUID, serviceName string, token *oauth2.Token) error {
	var existingToken models.OAuthToken
	err := database.DB.Where("user_id = ? AND service_name = ?", userID, serviceName).First(&existingToken).Error
	
    if err != nil {
        oauthToken := models.FromOAuth2Token(userID, serviceName, token)
        oauthToken.IsActive = true
        return database.DB.Create(oauthToken).Error
    }
	
    existingToken.UpdateFromOAuth2Token(token)
    existingToken.IsActive = true
    return database.DB.Save(&existingToken).Error
}

func (s *OAuthService) GetToken(userID uuid.UUID, serviceName string) (*oauth2.Token, error) {
	var oauthToken models.OAuthToken
	err := database.DB.Where("user_id = ? AND service_name = ? AND is_active = ?", userID, serviceName, true).First(&oauthToken).Error
	if err != nil {
		alt := serviceName
		if alt == "gmail" { alt = "google" } else if alt == "google" { alt = "gmail" }
		if alt != serviceName {
			if err2 := database.DB.Where("user_id = ? AND service_name = ? AND is_active = ?", userID, alt, true).First(&oauthToken).Error; err2 == nil {
				return oauthToken.ToOAuth2Token(), nil
			}
		}
		return nil, fmt.Errorf("no active token found for user %s and service %s: %v", userID, serviceName, err)
	}
	
	return oauthToken.ToOAuth2Token(), nil
}

func (s *OAuthService) GetTokenWithRefresh(userID uuid.UUID, serviceName string, config *oauth2.Config) (*oauth2.Token, error) {
	var oauthToken models.OAuthToken
	err := database.DB.Where("user_id = ? AND service_name = ? AND is_active = ?", userID, serviceName, true).First(&oauthToken).Error
	if err != nil {
		return nil, fmt.Errorf("no active token found for user %s and service %s: %v", userID, serviceName, err)
	}
	
	log.Printf("[OAuth %s] Token found for user %s", serviceName, userID)
	log.Printf("[OAuth %s] Token expires at: %v (expired: %v)", serviceName, oauthToken.ExpiresAt, oauthToken.IsExpired())
	log.Printf("[OAuth %s] Has refresh token: %v", serviceName, oauthToken.RefreshToken != "")
	
	base := oauthToken.ToOAuth2Token()
	if base.Expiry.IsZero() && oauthToken.RefreshToken != "" {
		base.Expiry = time.Now().Add(-time.Minute)
	}
	
	if oauthToken.IsExpired() || oauthToken.NeedsRefresh() {
		log.Printf("[OAuth %s] Token expired or needs refresh, attempting to refresh...", serviceName)
	}
	
	ts := config.TokenSource(context.Background(), base)
	fresh, err := ts.Token()
	if err != nil {
		log.Printf("[OAuth %s] ❌ Failed to obtain/refresh token for user %s: %v", serviceName, userID, err)
		log.Printf("[OAuth %s] Marking token as inactive", serviceName)
		oauthToken.IsActive = false
		database.DB.Save(&oauthToken)
		return nil, fmt.Errorf("failed to obtain/refresh token: %v", err)
	}
	
	if fresh.AccessToken != base.AccessToken {
		log.Printf("[OAuth %s] ✓ Token refreshed successfully", serviceName)
	} else {
		log.Printf("[OAuth %s] Token still valid, no refresh needed", serviceName)
	}
	
	oauthToken.UpdateFromOAuth2Token(fresh)
	if err := database.DB.Save(&oauthToken).Error; err != nil {
		log.Printf("[OAuth %s] Failed to save updated token: %v", serviceName, err)
	} else {
		log.Printf("[OAuth %s] Token saved to database", serviceName)
	}
	return fresh, nil
}

func (s *OAuthService) RevokeToken(userID uuid.UUID, serviceName string) error {
    alias := serviceName
    if serviceName == "gmail" {
        alias = "google"
    } else if serviceName == "google" {
        alias = "gmail"
    }
    now := time.Now()
    q := database.DB.Model(&models.OAuthToken{}).
        Where("user_id = ? AND (service_name = ? OR service_name = ?)", userID, serviceName, alias).
        Updates(map[string]interface{}{"is_active": false, "updated_at": now})
    return q.Error
}

func (s *OAuthService) GetUserTokens(userID uuid.UUID) ([]models.OAuthToken, error) {
	var tokens []models.OAuthToken
	err := database.DB.Where("user_id = ? AND is_active = ?", userID, true).Find(&tokens).Error
	return tokens, err
}

func (s *OAuthService) HasToken(userID uuid.UUID, serviceName string) bool {
	var count int64
	err := database.DB.Model(&models.OAuthToken{}).Where("user_id = ? AND service_name = ? AND is_active = ?", userID, serviceName, true).Count(&count).Error
	return err == nil && count > 0
}

func (s *OAuthService) CleanupExpiredTokens() error {
	now := time.Now()
	err := database.DB.Model(&models.OAuthToken{}).Where("expires_at < ? AND is_active = ?", now, true).Updates(map[string]interface{}{
		"is_active":  false,
		"updated_at": now,
	}).Error
	
	if err != nil {
		log.Printf("Failed to cleanup expired tokens: %v", err)
	}
	
	return err
}
