package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"area-server/internal/config"
	"area-server/internal/database"
	"area-server/internal/models"
    "area-server/internal/services"
	"area-server/pkg/auth"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/github"
	"golang.org/x/oauth2/google"
)

type AuthHandler struct {
	jwtManager *auth.JWTManager
	config     *config.Config
}

func NewAuthHandler(jwtManager *auth.JWTManager, cfg *config.Config) *AuthHandler {
	return &AuthHandler{
		jwtManager: jwtManager,
		config:     cfg,
	}
}

type RegisterRequest struct {
	Email     string `json:"email" binding:"required,email"`
	Username  string `json:"username" binding:"required,min=3,max=20"`
	Password  string `json:"password" binding:"required,min=6"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Token     string      `json:"token"`
	User      models.User `json:"user"`
	ExpiresAt time.Time   `json:"expires_at"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var existingUser models.User
	if err := database.DB.Where("email = ? OR username = ?", req.Email, req.Username).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "User with this email or username already exists"})
		return
	}

	hashedPassword, err := auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	user := models.User{
		ID:        uuid.New(),
		Email:     req.Email,
		Username:  req.Username,
		Password:  hashedPassword,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		IsActive:  true,
		IsAdmin:   false,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	token, err := h.jwtManager.GenerateToken(user.ID, user.Email, user.Username, user.IsAdmin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	user.Password = ""

	c.JSON(http.StatusCreated, AuthResponse{
		Token:     token,
		User:      user,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := database.DB.Where("email = ?", req.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	if !user.IsActive {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Account is deactivated"})
		return
	}

	if !auth.CheckPasswordHash(req.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	token, err := h.jwtManager.GenerateToken(user.ID, user.Email, user.Username, user.IsAdmin)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	user.Password = ""

	c.JSON(http.StatusOK, AuthResponse{
		Token:     token,
		User:      user,
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})
}

func (h *AuthHandler) Profile(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var user models.User
	if err := database.DB.Where("id = ?", userID).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	user.Password = ""

	c.JSON(http.StatusOK, user)
}

func (h *AuthHandler) RefreshToken(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
		return
	}

	token := authHeader[7:]
	newToken, err := h.jwtManager.RefreshToken(token)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"token":      newToken,
		"expires_at": time.Now().Add(24 * time.Hour),
	})
}

func (h *AuthHandler) GoogleLogin(c *gin.Context) {
    finalRedirect := c.Query("redirect")
    if finalRedirect == "" {
        finalRedirect = "http://localhost:8081/applets"
    }

    isDeepLink := func(v string) bool {
        u, err := url.Parse(v)
        if err != nil {
            return false
        }
        if u.Scheme == "" {
            return false
        }
        return !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https")
    }

    redirectURL := h.config.OAuth.Google.RedirectURLLogin
    if isDeepLink(finalRedirect) && h.config.OAuth.Google.RedirectURLLoginMobile != "" {
        redirectURL = h.config.OAuth.Google.RedirectURLLoginMobile
    }

    oauthConfig := &oauth2.Config{
		ClientID:     h.config.OAuth.Google.ClientID,
		ClientSecret: h.config.OAuth.Google.ClientSecret,
        RedirectURL:  redirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}

	authURL := oauthConfig.AuthCodeURL(finalRedirect, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
	c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

type GoogleUserInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
}


func (h *AuthHandler) GoogleCallback(c *gin.Context) {
	finalRedirect := c.Query("state")
	if finalRedirect == "" {
		finalRedirect = "http://localhost:8081/applets"
	}

	code := c.Query("code")
	if code == "" {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=no_code", finalRedirect))
		return
	}

    redirectURL := h.config.OAuth.Google.RedirectURLLogin
    if u, err := url.Parse(finalRedirect); err == nil {
        if u.Scheme != "" && !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") && h.config.OAuth.Google.RedirectURLLoginMobile != "" {
            redirectURL = h.config.OAuth.Google.RedirectURLLoginMobile
        }
    }

    oauthConfig := &oauth2.Config{
		ClientID:     h.config.OAuth.Google.ClientID,
		ClientSecret: h.config.OAuth.Google.ClientSecret,
        RedirectURL:  redirectURL,
		Scopes: []string{
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
		},
		Endpoint: google.Endpoint,
	}

	token, err := oauthConfig.Exchange(context.Background(), code)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=exchange_failed", finalRedirect))
		return
	}

	client := oauthConfig.Client(context.Background(), token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=userinfo_failed", finalRedirect))
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=read_failed", finalRedirect))
		return
	}

	var googleUser GoogleUserInfo
	if err := json.Unmarshal(body, &googleUser); err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=parse_failed", finalRedirect))
		return
	}

	var user models.User
	err = database.DB.Where("email = ?", googleUser.Email).First(&user).Error
	if err != nil {
		// Créer un username à partir du nom Google ou de l'email
		username := googleUser.Name
		if username == "" {
			username = googleUser.Email
		}
		
		user = models.User{
			ID:        uuid.New(),
			Email:     googleUser.Email,
            Username:  username,
			FirstName: googleUser.GivenName,
			LastName:  googleUser.FamilyName,
			IsActive:  true,
			IsAdmin:   false,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if err := database.DB.Create(&user).Error; err != nil {
			c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=create_user_failed", finalRedirect))
			return
		}
    } else {
        // Mettre à jour les informations si elles sont manquantes
        needsUpdate := false
        if user.Username == "" || user.Username == user.Email {
            user.Username = googleUser.Name
            if user.Username == "" {
                user.Username = user.Email
            }
            needsUpdate = true
        }
        if user.FirstName == "" && googleUser.GivenName != "" {
            user.FirstName = googleUser.GivenName
            needsUpdate = true
        }
        if user.LastName == "" && googleUser.FamilyName != "" {
            user.LastName = googleUser.FamilyName
            needsUpdate = true
        }
        if needsUpdate {
            user.UpdatedAt = time.Now()
            database.DB.Save(&user)
        }
	}

    _ = services.NewOAuthService().StoreToken(user.ID, "gmail", token)

    jwtToken, err := h.jwtManager.GenerateToken(user.ID, user.Email, user.Username, user.IsAdmin)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=token_failed", finalRedirect))
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=success&token=%s", finalRedirect, jwtToken))
}

// GitHub OAuth
func (h *AuthHandler) GitHubLogin(c *gin.Context) {
    finalRedirect := c.Query("redirect")
    if finalRedirect == "" {
        finalRedirect = "http://localhost:8081/applets"
    }

    redirectURL := h.config.OAuth.GitHub.RedirectURLLogin
    clientID := h.config.OAuth.GitHub.ClientID
    clientSecret := h.config.OAuth.GitHub.ClientSecret
    if u, err := url.Parse(finalRedirect); err == nil {
        if u.Scheme != "" && !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") {
            if h.config.OAuth.GitHub.RedirectURLLoginMobile != "" {
                redirectURL = h.config.OAuth.GitHub.RedirectURLLoginMobile
            }
            if h.config.OAuth.GitHub.LoginMobileClientID != "" {
                clientID = h.config.OAuth.GitHub.LoginMobileClientID
            }
            if h.config.OAuth.GitHub.LoginMobileClientSecret != "" {
                clientSecret = h.config.OAuth.GitHub.LoginMobileClientSecret
            }
        }
    }

    oauthConfig := &oauth2.Config{
        ClientID:     clientID,
        ClientSecret: clientSecret,
        RedirectURL:  redirectURL,
        Scopes:       []string{"user:email", "read:user"},
        Endpoint:     github.Endpoint,
    }

	authURL := oauthConfig.AuthCodeURL(finalRedirect, oauth2.AccessTypeOffline)
	c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

type GitHubUserInfo struct {
	ID        int    `json:"id"`
	Login     string `json:"login"`
	Email     string `json:"email"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
}

type GitHubEmail struct {
	Email      string `json:"email"`
	Primary    bool   `json:"primary"`
	Verified   bool   `json:"verified"`
	Visibility string `json:"visibility"`
}

func (h *AuthHandler) GitHubCallback(c *gin.Context) {
    finalRedirect := c.Query("state")
    if finalRedirect == "" {
        finalRedirect = "http://localhost:8081/applets"
    }

	code := c.Query("code")
	if code == "" {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=no_code", finalRedirect))
		return
	}

    redirectURL := h.config.OAuth.GitHub.RedirectURLLogin
    clientID := h.config.OAuth.GitHub.ClientID
    clientSecret := h.config.OAuth.GitHub.ClientSecret
    if u, err := url.Parse(finalRedirect); err == nil {
        if u.Scheme != "" && !strings.EqualFold(u.Scheme, "http") && !strings.EqualFold(u.Scheme, "https") {
            if h.config.OAuth.GitHub.RedirectURLLoginMobile != "" {
                redirectURL = h.config.OAuth.GitHub.RedirectURLLoginMobile
            }
            if h.config.OAuth.GitHub.LoginMobileClientID != "" {
                clientID = h.config.OAuth.GitHub.LoginMobileClientID
            }
            if h.config.OAuth.GitHub.LoginMobileClientSecret != "" {
                clientSecret = h.config.OAuth.GitHub.LoginMobileClientSecret
            }
        }
    }

    oauthConfig := &oauth2.Config{
        ClientID:     clientID,
        ClientSecret: clientSecret,
        RedirectURL:  redirectURL,
        Scopes:       []string{"user:email", "read:user"},
        Endpoint:     github.Endpoint,
    }

	token, err := oauthConfig.Exchange(context.Background(), code)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=exchange_failed", finalRedirect))
		return
	}

	client := oauthConfig.Client(context.Background(), token)
	
	// Get user info
	resp, err := client.Get("https://api.github.com/user")
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=userinfo_failed", finalRedirect))
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=read_failed", finalRedirect))
		return
	}

	var githubUser GitHubUserInfo
	if err := json.Unmarshal(body, &githubUser); err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=parse_failed", finalRedirect))
		return
	}

	// Get primary email if not provided
	if githubUser.Email == "" {
		emailResp, err := client.Get("https://api.github.com/user/emails")
		if err == nil {
			defer emailResp.Body.Close()
			emailBody, err := io.ReadAll(emailResp.Body)
			if err == nil {
				var emails []GitHubEmail
				if err := json.Unmarshal(emailBody, &emails); err == nil {
					for _, email := range emails {
						if email.Primary && email.Verified {
							githubUser.Email = email.Email
							break
						}
					}
				}
			}
		}
	}

	if githubUser.Email == "" {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=no_email", finalRedirect))
		return
	}

	var user models.User
	err = database.DB.Where("email = ?", githubUser.Email).First(&user).Error
	if err != nil {
		// Create username from GitHub login or name
		username := githubUser.Login
		if username == "" {
			username = githubUser.Email
		}

		// Split name into first and last name
		firstName := ""
		lastName := ""
		if githubUser.Name != "" {
			nameParts := strings.Split(githubUser.Name, " ")
			if len(nameParts) > 0 {
				firstName = nameParts[0]
			}
			if len(nameParts) > 1 {
				lastName = strings.Join(nameParts[1:], " ")
			}
		}

		user = models.User{
			ID:        uuid.New(),
			Email:     githubUser.Email,
			Username:  username,
			FirstName: firstName,
			LastName:  lastName,
			IsActive:  true,
			IsAdmin:   false,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}

		if err := database.DB.Create(&user).Error; err != nil {
			c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=create_user_failed", finalRedirect))
			return
		}
	} else {
		// Update information if missing
		needsUpdate := false
		if user.Username == "" || user.Username == user.Email {
			user.Username = githubUser.Login
			if user.Username == "" {
				user.Username = user.Email
			}
			needsUpdate = true
		}
		if user.FirstName == "" && githubUser.Name != "" {
			nameParts := strings.Split(githubUser.Name, " ")
			if len(nameParts) > 0 {
				user.FirstName = nameParts[0]
				needsUpdate = true
			}
		}
		if user.LastName == "" && githubUser.Name != "" {
			nameParts := strings.Split(githubUser.Name, " ")
			if len(nameParts) > 1 {
				user.LastName = strings.Join(nameParts[1:], " ")
				needsUpdate = true
			}
		}
		if needsUpdate {
			user.UpdatedAt = time.Now()
			database.DB.Save(&user)
		}
	}

    _ = services.NewOAuthService().StoreToken(user.ID, "github", token)

    jwtToken, err := h.jwtManager.GenerateToken(user.ID, user.Email, user.Username, user.IsAdmin)
	if err != nil {
		c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=error&message=token_failed", finalRedirect))
		return
	}

	c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s?status=success&token=%s", finalRedirect, jwtToken))
}
