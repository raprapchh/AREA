package handlers

import (
    "encoding/base64"
    "fmt"
    "log"
    "net/http"
    "net/url"
    "strings"
    "crypto/sha256"
    crand "crypto/rand"

    "area-server/internal/config"
    "area-server/internal/connectors"
    "area-server/internal/database"
    "area-server/internal/models"
    "area-server/internal/services"
    "area-server/pkg/auth"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "golang.org/x/oauth2"
    "golang.org/x/oauth2/google"
	"golang.org/x/oauth2/github"
    msazure "golang.org/x/oauth2/microsoft"
    "golang.org/x/oauth2/spotify"
    "sync"
)

var xPkceStore = struct{ m map[string]string; mu sync.Mutex }{m: map[string]string{}}

func storeXPKCE(state, verifier string) {
    xPkceStore.mu.Lock()
    xPkceStore.m[state] = verifier
    xPkceStore.mu.Unlock()
}

func popXPKCE(state string) (string, bool) {
    xPkceStore.mu.Lock()
    v, ok := xPkceStore.m[state]
    if ok { delete(xPkceStore.m, state) }
    xPkceStore.mu.Unlock()
    return v, ok
}

// LinkedIn OAuth state storage
var linkedinStateStore = struct{ m map[string]string; mu sync.Mutex }{m: map[string]string{}}

func storeLinkedInState(state, userID string) {
    linkedinStateStore.mu.Lock()
    linkedinStateStore.m[state] = userID
    linkedinStateStore.mu.Unlock()
}

func popLinkedInState(state string) (string, bool) {
    linkedinStateStore.mu.Lock()
    userID, ok := linkedinStateStore.m[state]
    if ok { delete(linkedinStateStore.m, state) }
    linkedinStateStore.mu.Unlock()
    return userID, ok
}

func generateCodeVerifier() (string, error) {
    b := make([]byte, 64)
    if _, err := crand.Read(b); err != nil { return "", err }
    // base64url without padding
    return base64.RawURLEncoding.EncodeToString(b), nil
}

func codeChallengeS256(verifier string) string {
    sum := sha256.Sum256([]byte(verifier))
    return base64.RawURLEncoding.EncodeToString(sum[:])
}


type OAuthConnectionsHandler struct {
	jwtManager   *auth.JWTManager
	oauthService *services.OAuthService
	config       *config.Config
}

func NewOAuthConnectionsHandler(jwtManager *auth.JWTManager, cfg *config.Config) *OAuthConnectionsHandler {
	return &OAuthConnectionsHandler{
		jwtManager:   jwtManager,
		oauthService: services.NewOAuthService(),
		config:       cfg,
	}
}

func (h *OAuthConnectionsHandler) GetUserConnections(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	tokens, err := h.oauthService.GetUserTokens(userID.(uuid.UUID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get user connections"})
		return
	}

	connections := make([]map[string]interface{}, len(tokens))
	for i, token := range tokens {
		connections[i] = map[string]interface{}{
			"service":      token.ServiceName,
			"is_active":    token.IsActive,
			"expires_at":   token.ExpiresAt,
			"connected_at": token.CreatedAt,
		}
	}

	c.JSON(http.StatusOK, gin.H{"connections": connections})
}

func (h *OAuthConnectionsHandler) ConnectGoogle(c *gin.Context) {
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
        return
    }

    platform := strings.ToLower(c.Query("platform"))
    returnTo := strings.TrimSpace(c.Query("return"))
    redirect := h.config.OAuth.Google.RedirectURLOAuth
    if platform == "mobile" {
        redirect = h.config.OAuth.Google.RedirectURLOAuthMobile
    }

    oauthConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.Google.ClientID,
        ClientSecret: h.config.OAuth.Google.ClientSecret,
        RedirectURL:  redirect,
		Scopes: []string{
			"https://www.googleapis.com/auth/gmail.readonly",
			"https://www.googleapis.com/auth/gmail.send",
			"https://www.googleapis.com/auth/userinfo.email",
			"https://www.googleapis.com/auth/userinfo.profile",
			"https://www.googleapis.com/auth/calendar",
			"https://www.googleapis.com/auth/calendar.events",
			"https://www.googleapis.com/auth/drive",
			"https://www.googleapis.com/auth/drive.file",
			"https://www.googleapis.com/auth/spreadsheets",
			"https://www.googleapis.com/auth/documents",
			"https://www.googleapis.com/auth/tasks",
		},
		Endpoint: google.Endpoint,
	}

    suf := ""
    if platform == "mobile" { suf = "_mobile" }
    state := fmt.Sprintf("%s_%s%s", userID.(uuid.UUID).String(), "google", suf)
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state = state + "_" + enc
    }
    authURL := oauthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
    c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

func (h *OAuthConnectionsHandler) ConnectDiscord(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

    platform := c.Query("platform")
    returnTo := strings.TrimSpace(c.Query("return"))
    redirect := h.config.OAuth.Discord.RedirectURL
    if platform == "mobile" && h.config.OAuth.Discord.RedirectURLMobile != "" {
        redirect = h.config.OAuth.Discord.RedirectURLMobile
    }

    discordConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.Discord.ClientID,
        ClientSecret: h.config.OAuth.Discord.ClientSecret,
        RedirectURL:  redirect,
        Scopes:       []string{"identify", "email", "guilds"},
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://discord.com/oauth2/authorize",
            TokenURL: "https://discord.com/api/oauth2/token",
        },
    }

    suf := ""
    if platform == "mobile" { suf = "_mobile" }
    state := fmt.Sprintf("%s_%s%s", userID.(uuid.UUID).String(), "discord", suf)
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state = state + "_" + enc
    }
    authURL := discordConfig.AuthCodeURL(state)
    c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

func (h *OAuthConnectionsHandler) ConnectOutlook(c *gin.Context) {
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
        return
    }

    platform := c.Query("platform")
    returnTo := strings.TrimSpace(c.Query("return"))
    redirect := h.config.OAuth.Microsoft.RedirectURL
    if platform == "mobile" {
        redirect = h.config.OAuth.Microsoft.RedirectURLMobile
    }

    outlookConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.Microsoft.ClientID,
        ClientSecret: h.config.OAuth.Microsoft.ClientSecret,
        RedirectURL:  redirect,
        Scopes: []string{
            "offline_access",
            "https://graph.microsoft.com/User.Read",
            "https://graph.microsoft.com/Mail.Read",
            "https://graph.microsoft.com/Mail.Send",
            "https://graph.microsoft.com/Calendars.Read",
            "https://graph.microsoft.com/Calendars.ReadWrite",
            "https://graph.microsoft.com/Contacts.ReadWrite",
        },
        Endpoint: msazure.AzureADEndpoint(h.config.OAuth.Microsoft.Tenant),
    }

    suf := ""
    if platform == "mobile" { suf = "_mobile" }
    state := fmt.Sprintf("%s_%s%s", userID.(uuid.UUID).String(), "outlook", suf)
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state = state + "_" + enc
    }
    authURL := outlookConfig.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.ApprovalForce)
    c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

func (h *OAuthConnectionsHandler) ConnectGitHub(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

    // Use separate OAuth credentials for service connections
    platform := c.Query("platform")
    returnTo := strings.TrimSpace(c.Query("return"))

    var clientID, clientSecret, redirect string
    if platform == "mobile" {
        clientID = h.config.OAuth.GitHub.MobileClientID
        clientSecret = h.config.OAuth.GitHub.MobileClientSecret
        redirect = h.config.OAuth.GitHub.RedirectURLOAuthMobile
        if clientID == "" || clientSecret == "" || redirect == "" {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "GitHub mobile service OAuth is not configured (check *_OAUTH_*_MOBILE envs)"})
            return
        }
    } else {
        clientID = h.config.OAuth.GitHub.OAuthClientID
        clientSecret = h.config.OAuth.GitHub.OAuthClientSecret
        if clientID == "" { clientID = h.config.OAuth.GitHub.ClientID }
        if clientSecret == "" { clientSecret = h.config.OAuth.GitHub.ClientSecret }
        redirect = h.config.OAuth.GitHub.RedirectURLOAuth
        if clientID == "" || clientSecret == "" || redirect == "" {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "GitHub service OAuth is not configured"})
            return
        }
    }

    githubConfig := &oauth2.Config{
        ClientID:     clientID,
        ClientSecret: clientSecret,
        RedirectURL:  redirect,
        Scopes:       []string{"user:email", "read:user", "repo", "notifications"},
        Endpoint:     github.Endpoint,
    }

    suf := ""
    if platform == "mobile" { suf = "_mobile" }
    state := fmt.Sprintf("%s_%s%s", userID.(uuid.UUID).String(), "github", suf)
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state = state + "_" + enc
    }
    authURL := githubConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
    c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

func (h *OAuthConnectionsHandler) ConnectDropbox(c *gin.Context) {
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
        return
    }

    platform := c.Query("platform")
    returnTo := strings.TrimSpace(c.Query("return"))
    redirect := h.config.OAuth.Dropbox.RedirectURL
    if platform == "mobile" && h.config.OAuth.Dropbox.RedirectURLMobile != "" {
        redirect = h.config.OAuth.Dropbox.RedirectURLMobile
    }

    dropboxConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.Dropbox.ClientID,
        ClientSecret: h.config.OAuth.Dropbox.ClientSecret,
        RedirectURL:  redirect,
        Scopes:       []string{"files.metadata.read", "files.content.write", "sharing.write"},
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://www.dropbox.com/oauth2/authorize",
            TokenURL: "https://api.dropboxapi.com/oauth2/token",
        },
    }

    suf := ""
    if platform == "mobile" { suf = "_mobile" }
    state := fmt.Sprintf("%s_%s%s", userID.(uuid.UUID).String(), "dropbox", suf)
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state = state + "_" + enc
    }
    // Dropbox needs token_access_type=offline to return a refresh token
    authURL := dropboxConfig.AuthCodeURL(state, oauth2.SetAuthURLParam("token_access_type", "offline"))
    c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

func (h *OAuthConnectionsHandler) GoogleCallback(c *gin.Context) {
    code := c.Query("code")
    if code == "" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" {
            base = h.config.Public.OAuthPublicBase
        }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=google&message=no_code")
        return
    }
    state := c.Query("state")
    if state == "" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" {
            base = h.config.Public.OAuthPublicBase
        }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=google&message=no_state")
        return
    }

    parts := strings.Split(state, "_")
    if len(parts) < 2 || parts[1] != "google" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" {
            base = h.config.Public.OAuthPublicBase
        }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=google&message=invalid_state")
        return
    }
    userID, err := uuid.Parse(parts[0])
    if err != nil {
        c.Redirect(http.StatusTemporaryRedirect, "http://localhost:8081/connections?status=error&service=google&message=invalid_user")
        return
    }

    // Choose redirect deterministically based on platform contained in state
    isMobile := len(parts) >= 3 && parts[2] == "mobile"
    redirectForExchange := h.config.OAuth.Google.RedirectURLOAuth
    if isMobile {
        redirectForExchange = h.config.OAuth.Google.RedirectURLOAuthMobile
    }
    config := &oauth2.Config{
        ClientID:     h.config.OAuth.Google.ClientID,
        ClientSecret: h.config.OAuth.Google.ClientSecret,
        RedirectURL:  redirectForExchange,
        Scopes: []string{
            "https://www.googleapis.com/auth/gmail.readonly",
            "https://www.googleapis.com/auth/gmail.send",
            "https://www.googleapis.com/auth/userinfo.email",
            "https://www.googleapis.com/auth/userinfo.profile",
            "https://www.googleapis.com/auth/calendar",
            "https://www.googleapis.com/auth/calendar.events",
            "https://www.googleapis.com/auth/drive",
            "https://www.googleapis.com/auth/drive.file",
            "https://www.googleapis.com/auth/spreadsheets",
            "https://www.googleapis.com/auth/documents",
        },
        Endpoint: google.Endpoint,
    }

    token, err := config.Exchange(c.Request.Context(), code)
    if err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" {
            base = h.config.Public.OAuthPublicBase
        }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=google&message=exchange_failed")
        return
    }

    if err := h.oauthService.StoreToken(userID, "gmail", token); err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" {
            base = h.config.Public.OAuthPublicBase
        }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=google&message=store_failed")
        return
    }
    // Determine final redirect
    var returnTo string
    if len(parts) >= 4 {
        encJoined := strings.Join(parts[3:], "_")
        if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil {
            returnTo = string(dec)
        }
    }
    if returnTo != "" {
        c.Redirect(http.StatusTemporaryRedirect, returnTo)
        return
    }
    if isMobile && h.config.Public.OAuthPublicBase != "" {
        c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/connections?status=success&service=google", h.config.Public.OAuthPublicBase))
        return
    }
    c.Redirect(http.StatusTemporaryRedirect, "http://localhost:8081/applets?status=success&service=google")
}

func (h *OAuthConnectionsHandler) DiscordCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
	if code == "" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=discord&message=no_code")
		return
	}
	if state == "" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=discord&message=no_state")
		return
	}

    parts := strings.Split(state, "_")
    if len(parts) < 2 || parts[1] != "discord" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=discord&message=invalid_state")
        return
    }
	userID, err := uuid.Parse(parts[0])
	if err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
		c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=discord&message=invalid_user")
		return
	}

    isMobile := len(parts) >= 3 && parts[2] == "mobile"
    redirectForExchange := h.config.OAuth.Discord.RedirectURL
    if isMobile && h.config.OAuth.Discord.RedirectURLMobile != "" {
        redirectForExchange = h.config.OAuth.Discord.RedirectURLMobile
    }
    discordConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.Discord.ClientID,
        ClientSecret: h.config.OAuth.Discord.ClientSecret,
        RedirectURL:  redirectForExchange,
        Scopes:       []string{"identify", "email", "guilds"},
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://discord.com/oauth2/authorize",
            TokenURL: "https://discord.com/api/oauth2/token",
        },
    }

    token, err := discordConfig.Exchange(c.Request.Context(), code)
    if err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=discord&message=exchange_failed")
        return
    }
    if err := h.oauthService.StoreToken(userID, "discord", token); err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=discord&message=store_failed")
        return
    }

    var returnTo string
    if len(parts) >= 4 {
        encJoined := strings.Join(parts[3:], "_")
        if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) }
    }
    if returnTo != "" { c.Redirect(http.StatusTemporaryRedirect, returnTo); return }
    if isMobile && h.config.Public.OAuthPublicBase != "" {
        c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/connections?status=success&service=discord", h.config.Public.OAuthPublicBase))
        return
    }
    c.Redirect(http.StatusTemporaryRedirect, "http://localhost:8081/connections?status=success&service=discord")
}

func (h *OAuthConnectionsHandler) OutlookCallback(c *gin.Context) {
    code := c.Query("code")
    state := c.Query("state")
    if code == "" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" {
            base = h.config.Public.OAuthPublicBase
        }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=outlook&message=no_code")
        return
    }
    if state == "" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" {
            base = h.config.Public.OAuthPublicBase
        }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=outlook&message=no_state")
        return
    }

    parts := strings.Split(state, "_")
    if len(parts) < 2 || parts[1] != "outlook" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" {
            base = h.config.Public.OAuthPublicBase
        }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=outlook&message=invalid_state")
        return
    }
    userID, err := uuid.Parse(parts[0])
    if err != nil {
        c.Redirect(http.StatusTemporaryRedirect, "http://localhost:8081/connections?status=error&service=outlook&message=invalid_user")
        return
    }

    // Choose redirect based on platform contained in state
    isMobile := len(parts) >= 3 && parts[2] == "mobile"
    redirectForExchange := h.config.OAuth.Microsoft.RedirectURL
    if isMobile {
        redirectForExchange = h.config.OAuth.Microsoft.RedirectURLMobile
    }
    outlookConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.Microsoft.ClientID,
        ClientSecret: h.config.OAuth.Microsoft.ClientSecret,
        RedirectURL:  redirectForExchange,
        Scopes: []string{
            "offline_access",
            "https://graph.microsoft.com/User.Read",
            "https://graph.microsoft.com/Mail.Read",
            "https://graph.microsoft.com/Mail.Send",
            "https://graph.microsoft.com/Calendars.Read",
            "https://graph.microsoft.com/Calendars.ReadWrite",
            "https://graph.microsoft.com/Contacts.ReadWrite",
        },
        Endpoint: msazure.AzureADEndpoint(h.config.OAuth.Microsoft.Tenant),
    }

    token, err := outlookConfig.Exchange(c.Request.Context(), code)
    if err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" {
            base = h.config.Public.OAuthPublicBase
        }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=outlook&message=exchange_failed")
        return
    }
    if err := h.oauthService.StoreToken(userID, "outlook", token); err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" {
            base = h.config.Public.OAuthPublicBase
        }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=outlook&message=store_failed")
        return
    }
    var returnTo string
    if len(parts) >= 4 {
        encJoined := strings.Join(parts[3:], "_")
        if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil {
            returnTo = string(dec)
        }
    }
    if returnTo != "" {
        c.Redirect(http.StatusTemporaryRedirect, returnTo)
        return
    }
    if isMobile && h.config.Public.OAuthPublicBase != "" {
        c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/connections?status=success&service=outlook", h.config.Public.OAuthPublicBase))
        return
    }
    c.Redirect(http.StatusTemporaryRedirect, "http://localhost:8081/connections?status=success&service=outlook")
}

func (h *OAuthConnectionsHandler) GitHubCallback(c *gin.Context) {
    code := c.Query("code")
    state := c.Query("state")
    if code == "" || state == "" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=github&message=missing_params")
        return
    }

    parts := strings.Split(state, "_")
    if len(parts) < 2 || parts[1] != "github" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=github&message=invalid_state")
        return
    }
    userID, err := uuid.Parse(parts[0])
    if err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=github&message=invalid_user")
        return
    }

    isMobile := len(parts) >= 3 && parts[2] == "mobile"
    var redirect, clientID, clientSecret string
    if isMobile {
        redirect = h.config.OAuth.GitHub.RedirectURLOAuthMobile
        clientID = h.config.OAuth.GitHub.MobileClientID
        clientSecret = h.config.OAuth.GitHub.MobileClientSecret
        if clientID == "" || clientSecret == "" || redirect == "" {
            base := "http://localhost:8081"
            if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
            c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=github&message=mobile_oauth_not_configured")
            return
        }
    } else {
        redirect = h.config.OAuth.GitHub.RedirectURLOAuth
        clientID = h.config.OAuth.GitHub.OAuthClientID
        clientSecret = h.config.OAuth.GitHub.OAuthClientSecret
        if clientID == "" { clientID = h.config.OAuth.GitHub.ClientID }
        if clientSecret == "" { clientSecret = h.config.OAuth.GitHub.ClientSecret }
        if clientID == "" || clientSecret == "" || redirect == "" {
            base := "http://localhost:8081"
            if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
            c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=github&message=oauth_not_configured")
            return
        }
    }

    githubConfig := &oauth2.Config{
        ClientID:     clientID,
        ClientSecret: clientSecret,
        RedirectURL:  redirect,
        Scopes:       []string{"user:email", "read:user"},
        Endpoint:     github.Endpoint,
    }

    token, err := githubConfig.Exchange(c.Request.Context(), code)
    if err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=github&message=exchange_failed")
        return
    }
    if err := h.oauthService.StoreToken(userID, "github", token); err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=github&message=store_failed")
        return
    }

    var returnTo string
    if len(parts) >= 4 {
        encJoined := strings.Join(parts[3:], "_")
        if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) }
    }
    if returnTo != "" { c.Redirect(http.StatusTemporaryRedirect, returnTo); return }
    if isMobile && h.config.Public.OAuthPublicBase != "" {
        c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/connections?status=success&service=github", h.config.Public.OAuthPublicBase))
        return
    }
    c.Redirect(http.StatusTemporaryRedirect, "http://localhost:8081/connections?status=success&service=github")
}

func (h *OAuthConnectionsHandler) DropboxCallback(c *gin.Context) {
    code := c.Query("code")
    state := c.Query("state")
    if code == "" || state == "" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=dropbox&message=missing_params")
        return
    }

    parts := strings.Split(state, "_")
    if len(parts) < 2 || parts[1] != "dropbox" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=dropbox&message=invalid_state")
        return
    }
    userID, err := uuid.Parse(parts[0])
    if err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=dropbox&message=invalid_user")
        return
    }

    isMobile := len(parts) >= 3 && parts[2] == "mobile"
    redirectForExchange := h.config.OAuth.Dropbox.RedirectURL
    if isMobile && h.config.OAuth.Dropbox.RedirectURLMobile != "" {
        redirectForExchange = h.config.OAuth.Dropbox.RedirectURLMobile
    }
    dropboxConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.Dropbox.ClientID,
        ClientSecret: h.config.OAuth.Dropbox.ClientSecret,
        RedirectURL:  redirectForExchange,
        Scopes:       []string{"files.metadata.read", "files.content.write", "sharing.write"},
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://www.dropbox.com/oauth2/authorize",
            TokenURL: "https://api.dropboxapi.com/oauth2/token",
        },
    }

    token, err := dropboxConfig.Exchange(c.Request.Context(), code)
    if err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=dropbox&message=exchange_failed")
        return
    }
    if err := h.oauthService.StoreToken(userID, "dropbox", token); err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=dropbox&message=store_failed")
        return
    }

    var returnTo string
    if len(parts) >= 4 {
        encJoined := strings.Join(parts[3:], "_")
        if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) }
    }

    if returnTo != "" { c.Redirect(http.StatusTemporaryRedirect, returnTo); return }
    if isMobile && h.config.Public.OAuthPublicBase != "" {
        c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/connections?status=success&service=dropbox", h.config.Public.OAuthPublicBase))
        return
    }
    base := "http://localhost:8081"
    if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
    c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=success&service=dropbox")
}

func (h *OAuthConnectionsHandler) ConnectNotion(c *gin.Context) {
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
        return
    }

    platform := strings.ToLower(c.Query("platform"))
    returnTo := strings.TrimSpace(c.Query("return"))

    cfg := &oauth2.Config{
        ClientID:     h.config.OAuth.Notion.ClientID,
        ClientSecret: h.config.OAuth.Notion.ClientSecret,
        RedirectURL:  h.config.OAuth.Notion.RedirectURL,
        Endpoint: oauth2.Endpoint{ AuthURL: h.config.OAuth.Notion.AuthURL, TokenURL: h.config.OAuth.Notion.TokenURL },
    }

    suf := ""
    if platform == "mobile" { suf = "_mobile" }
    state := fmt.Sprintf("%s_%s%s", userID.(uuid.UUID).String(), "notion", suf)
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state = state + "_" + enc
    }
    url := cfg.AuthCodeURL(state, oauth2.SetAuthURLParam("owner", "user"))
    fmt.Printf("[Notion OAuth] Auth URL (platform=%s): %s\n", platform, url)
    c.JSON(http.StatusOK, gin.H{"auth_url": url})
}

func (h *OAuthConnectionsHandler) ConnectTrello(c *gin.Context) {
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
        return
    }
    platform := strings.ToLower(c.Query("platform"))
    returnTo := strings.TrimSpace(c.Query("return"))

    if h.config.OAuth.Trello.ClientID == "" || h.config.OAuth.Trello.RedirectURL == "" {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Trello credentials not configured (TRELLO_CLIENT_ID / TRELLO_REDIRECT_URL)"})
        return
    }

    suf := ""
    if platform == "mobile" { suf = "_mobile" }
    state := fmt.Sprintf("%s_%s%s", userID.(uuid.UUID).String(), "trello", suf)
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state = state + "_" + enc
    }

    cb := h.config.OAuth.Trello.RedirectURL
    if platform == "mobile" && h.config.OAuth.Trello.RedirectURLMobile != "" {
        cb = h.config.OAuth.Trello.RedirectURLMobile
    }
    if strings.Contains(cb, "?") {
        cb = cb + "&state=" + state
    } else {
        cb = cb + "?state=" + state
    }

    scopes := strings.TrimSpace(h.config.OAuth.Trello.Scopes)
    if scopes == "" { scopes = "read,write,account" }

    authURL := fmt.Sprintf("https://trello.com/1/authorize?expiration=never&name=%s&scope=%s&response_type=token&key=%s&callback_method=fragment&return_url=%s",
        url.QueryEscape("AREA"), url.QueryEscape(scopes), url.QueryEscape(h.config.OAuth.Trello.ClientID), url.QueryEscape(cb),
    )
    fmt.Printf("[Trello OAuth] Auth URL (platform=%s): %s\n", platform, authURL)
    c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

func (h *OAuthConnectionsHandler) ConnectGitLabService(c *gin.Context) {
    userID, exists := c.Get("user_id")
    if !exists { c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"}); return }
    platform := c.Query("platform")
    returnTo := strings.TrimSpace(c.Query("return"))
    _ = platform
    cfg := &oauth2.Config{
        ClientID:     h.config.OAuth.GitLab.ClientID,
        ClientSecret: h.config.OAuth.GitLab.ClientSecret,
        RedirectURL:  h.config.OAuth.GitLab.RedirectURL,
        Scopes:       strings.Fields(h.config.OAuth.GitLab.Scopes),
        Endpoint: oauth2.Endpoint{ AuthURL: h.config.OAuth.GitLab.AuthURL, TokenURL: h.config.OAuth.GitLab.TokenURL },
    }
    state := fmt.Sprintf("%s_%s", userID.(uuid.UUID).String(), "gitlab")
    if returnTo != "" { enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo)); state = state + "_" + enc }
    authURL := cfg.AuthCodeURL(state, oauth2.AccessTypeOffline)
    c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

func (h *OAuthConnectionsHandler) GitLabCallback(c *gin.Context) {
    state := c.Query("state")
    code := strings.TrimSpace(c.Query("code"))
    if state == "" || code == "" { c.JSON(http.StatusBadRequest, gin.H{"error": "Missing state or authorization code"}); return }
    parts := strings.Split(state, "_")
    if len(parts) < 2 { c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid state"}); return }
    uid, err := uuid.Parse(parts[0])
    if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user"}); return }
    cfg := &oauth2.Config{
        ClientID:     h.config.OAuth.GitLab.ClientID,
        ClientSecret: h.config.OAuth.GitLab.ClientSecret,
        RedirectURL:  h.config.OAuth.GitLab.RedirectURL,
        Scopes:       strings.Fields(h.config.OAuth.GitLab.Scopes),
        Endpoint: oauth2.Endpoint{ AuthURL: h.config.OAuth.GitLab.AuthURL, TokenURL: h.config.OAuth.GitLab.TokenURL },
    }
    tok, err := cfg.Exchange(c, code)
    if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": fmt.Sprintf("Failed to exchange token: %v", err)}); return }
    if err := h.oauthService.StoreToken(uid, "gitlab", tok); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store token"}); return
    }
    // auto-subscribe
    var svc models.Service
    if err := database.DB.Where("name = ?", "gitlab").First(&svc).Error; err == nil {
        var us models.UserService
        if err := database.DB.Where("user_id = ? AND service_id = ?", uid, svc.ID).First(&us).Error; err != nil {
            us = models.UserService{ UserID: uid, ServiceID: svc.ID, IsActive: true }
            _ = database.DB.Create(&us).Error
        } else { us.IsActive = true; _ = database.DB.Save(&us).Error }
    }
    var returnTo string
    if len(parts) >= 3 { encJoined := strings.Join(parts[2:], "_"); if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) } }
    if returnTo != "" { c.Redirect(http.StatusTemporaryRedirect, returnTo); return }
    base := "http://localhost:8081"
    if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
    c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=success&service=gitlab")
}

func (h *OAuthConnectionsHandler) TrelloCallback(c *gin.Context) {
    if c.Query("token") == "" {
        c.Header("Content-Type", "text/html; charset=utf-8")
        c.String(http.StatusOK, `<!doctype html><html><head><meta charset="utf-8"><title>Trello</title></head><body>
            <script>
                (function(){
                    var h = window.location.hash || '';
                    var m = h.match(/token=([^&]+)/);
                    if (m && m[1]) {
                        var u = new URL(window.location.href);
                        u.hash = '';
                        u.searchParams.set('token', m[1]);
                        window.location.replace(u.toString());
                    } else {
                        document.body.textContent = 'Missing token.';
                    }
                })();
            </script>
            </body></html>`)
        return
    }

    state := c.Query("state")
    parts := strings.Split(state, "_")
    if len(parts) < 2 { c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid state"}); return }
    userIDStr := parts[0]
    uid, err := uuid.Parse(userIDStr)
    if err != nil { c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user"}); return }

    tokenStr := strings.TrimSpace(c.Query("token"))
    if tokenStr == "" { c.JSON(http.StatusBadRequest, gin.H{"error": "Missing token"}); return }
    tok := &oauth2.Token{AccessToken: tokenStr, TokenType: "Bearer"}
    if err := h.oauthService.StoreToken(uid, "trello", tok); err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store token"})
        return
    }

    var svc models.Service
    if err := database.DB.Where("name = ?", "trello").First(&svc).Error; err == nil {
        var us models.UserService
        if err := database.DB.Where("user_id = ? AND service_id = ?", uid, svc.ID).First(&us).Error; err != nil {
            us = models.UserService{ UserID: uid, ServiceID: svc.ID, IsActive: true }
            _ = database.DB.Create(&us).Error
        } else {
            us.IsActive = true
            _ = database.DB.Save(&us).Error
        }
    }

    var returnTo string
    isMobile := len(parts) >= 3 && parts[2] == "mobile"
    if isMobile {
        if len(parts) >= 4 {
            encJoined := strings.Join(parts[3:], "_")
            if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) }
        }
    } else {
        if len(parts) >= 3 {
            encJoined := strings.Join(parts[2:], "_")
            if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) }
        }
    }

    if returnTo != "" { c.Redirect(http.StatusTemporaryRedirect, returnTo); return }
    base := h.config.Client.WebBaseURL
    if isMobile && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
    c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=success&service=trello")
}

func (h *OAuthConnectionsHandler) NotionCallback(c *gin.Context) {
    code := c.Query("code")
    state := c.Query("state")
    if code == "" || state == "" {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=notion&message=missing_params")
        return
    }

    parts := strings.Split(state, "_")
    if len(parts) < 2 || parts[1] != "notion" {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=notion&message=invalid_state")
        return
    }
    userID, err := uuid.Parse(parts[0])
    if err != nil {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=notion&message=invalid_user")
        return
    }

    cfg := &oauth2.Config{
        ClientID:     h.config.OAuth.Notion.ClientID,
        ClientSecret: h.config.OAuth.Notion.ClientSecret,
        RedirectURL:  h.config.OAuth.Notion.RedirectURL,
        Endpoint: oauth2.Endpoint{ AuthURL: h.config.OAuth.Notion.AuthURL, TokenURL: h.config.OAuth.Notion.TokenURL },
    }
    fmt.Printf("[Notion OAuth] Callback state=%s redirect=%s\n", state, cfg.RedirectURL)
    token, err := cfg.Exchange(c.Request.Context(), code)
    if err != nil {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=notion&message=exchange_failed")
        return
    }
    if err := h.oauthService.StoreToken(userID, "notion", token); err != nil {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=notion&message=store_failed")
        return
    }

    var returnTo string
    isMobile := len(parts) >= 3 && parts[2] == "mobile"
    if isMobile {
        if len(parts) >= 4 {
            encJoined := strings.Join(parts[3:], "_")
            if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) }
        }
    } else {
        if len(parts) >= 3 {
            encJoined := strings.Join(parts[2:], "_")
            if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) }
        }
    }
    if returnTo != "" {
        c.Redirect(http.StatusTemporaryRedirect, returnTo)
        return
    }
    base := h.config.Client.WebBaseURL
    if isMobile && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
    c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=success&service=notion")
}

func (h *OAuthConnectionsHandler) ConnectX(c *gin.Context) {
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
        return
    }

    platform := strings.ToLower(c.Query("platform"))
    returnTo := strings.TrimSpace(c.Query("return"))
    redirect := h.config.OAuth.X.RedirectURL
    if platform == "mobile" || strings.Contains(c.Request.Referer(), "ngrok") || strings.Contains(c.Request.Host, "ngrok") {
        if h.config.OAuth.X.RedirectURLMobile != "" {
            redirect = h.config.OAuth.X.RedirectURLMobile
        }
    }

    xConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.X.ClientID,
        ClientSecret: h.config.OAuth.X.ClientSecret,
        RedirectURL:  redirect,
        Scopes:       strings.Split(h.config.OAuth.X.Scopes, ","),
        Endpoint: oauth2.Endpoint{
            AuthURL:  h.config.OAuth.X.AuthURL,
            TokenURL: h.config.OAuth.X.TokenURL,
        },
    }

    suf := ""
    if platform == "mobile" { suf = "_mobile" }
    state := fmt.Sprintf("%s_%s%s", userID.(uuid.UUID).String(), "x", suf)
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state = state + "_" + enc
    }

    verifier, err := generateCodeVerifier()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate PKCE"})
        return
    }
    challenge := codeChallengeS256(verifier)
    storeXPKCE(state, verifier)
    c.SetCookie("x_pkce_"+state, verifier, 600, "/", "", false, true)

    authURL := xConfig.AuthCodeURL(state,
        oauth2.SetAuthURLParam("code_challenge", challenge),
        oauth2.SetAuthURLParam("code_challenge_method", "S256"),
    )
    c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

func (h *OAuthConnectionsHandler) XCallback(c *gin.Context) {
    code := c.Query("code")
    state := c.Query("state")
    if code == "" || state == "" {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=x&message=missing_params")
        return
    }

    parts := strings.Split(state, "_")
    if len(parts) < 2 || parts[1] != "x" {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=x&message=invalid_state")
        return
    }
    userID, err := uuid.Parse(parts[0])
    if err != nil {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=x&message=invalid_user")
        return
    }

    redirectForExchange := h.config.OAuth.X.RedirectURL
    isMobile := len(parts) >= 3 && parts[2] == "mobile"
    if isMobile && h.config.OAuth.X.RedirectURLMobile != "" {
        redirectForExchange = h.config.OAuth.X.RedirectURLMobile
    }
    xConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.X.ClientID,
        ClientSecret: h.config.OAuth.X.ClientSecret,
        RedirectURL:  redirectForExchange,
        Scopes:       strings.Split(h.config.OAuth.X.Scopes, ","),
        Endpoint: oauth2.Endpoint{
            AuthURL:  h.config.OAuth.X.AuthURL,
            TokenURL: h.config.OAuth.X.TokenURL,
        },
    }

    verifier, ok := popXPKCE(state)
    if !ok {
        if v, err := c.Cookie("x_pkce_"+state); err == nil && v != "" {
            verifier = v
            ok = true
            c.SetCookie("x_pkce_"+state, "", -1, "/", "", false, true)
        }
    }
    if !ok {
        base := h.config.Client.WebBaseURL
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=x&message=missing_pkce")
        return
    }

    token, err := xConfig.Exchange(c.Request.Context(), code, oauth2.SetAuthURLParam("code_verifier", verifier))
    if err != nil {
        base := h.config.Client.WebBaseURL
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=x&message=exchange_failed")
        return
    }

    if err := h.oauthService.StoreToken(userID, "x", token); err != nil {
        base := h.config.Client.WebBaseURL
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=x&message=store_failed")
        return
    }

    var returnTo string
    if len(parts) >= 4 {
        encJoined := strings.Join(parts[3:], "_")
        if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) }
    }
    if returnTo != "" { c.Redirect(http.StatusTemporaryRedirect, returnTo); return }

    base := h.config.Client.WebBaseURL
    if isMobile && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
    c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=success&service=x")
}

func (h *OAuthConnectionsHandler) ConnectSpotify(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

    platform := c.Query("platform")
    returnTo := strings.TrimSpace(c.Query("return"))
    redirect := h.config.OAuth.Spotify.RedirectURL
    if platform == "mobile" && h.config.OAuth.Spotify.RedirectURLMobile != "" {
        redirect = h.config.OAuth.Spotify.RedirectURLMobile
    }

    spotifyConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.Spotify.ClientID,
        ClientSecret: h.config.OAuth.Spotify.ClientSecret,
        RedirectURL:  redirect,
        Scopes:       []string{
            "user-read-playback-state",
            "user-modify-playback-state", 
            "user-read-currently-playing",
            "playlist-read-private",
            "playlist-modify-public",
            "playlist-modify-private",
            "user-library-read",
            "user-follow-modify",
        },
        Endpoint:     spotify.Endpoint,
    }

    suf := ""
    if platform == "mobile" { suf = "_mobile" }
	state := fmt.Sprintf("%s_%s%s", userID.(uuid.UUID).String(), "spotify", suf)
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state = state + "_" + enc
    }
    url := spotifyConfig.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("show_dialog", "true"))
	c.JSON(http.StatusOK, gin.H{"auth_url": url})
}

func (h *OAuthConnectionsHandler) SpotifyCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
    if code == "" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=spotify&message=no_code")
		return
	}
    if state == "" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=spotify&message=no_state")
		return
	}

    parts := strings.Split(state, "_")
    if len(parts) < 2 || parts[1] != "spotify" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=spotify&message=invalid_state")
        return
    }
	userID, err := uuid.Parse(parts[0])
	if err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=spotify&message=invalid_user")
		return
	}

    isMobile := len(parts) >= 3 && parts[2] == "mobile"
    redirect := h.config.OAuth.Spotify.RedirectURL
    if isMobile && h.config.OAuth.Spotify.RedirectURLMobile != "" {
        redirect = h.config.OAuth.Spotify.RedirectURLMobile
    }

    spotifyConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.Spotify.ClientID,
        ClientSecret: h.config.OAuth.Spotify.ClientSecret,
        RedirectURL:  redirect,
        Scopes:       []string{
            "user-read-playback-state",
            "user-modify-playback-state", 
            "user-read-currently-playing",
            "playlist-read-private",
            "playlist-modify-public",
            "playlist-modify-private",
        },
        Endpoint:     spotify.Endpoint,
    }

    token, err := spotifyConfig.Exchange(c.Request.Context(), code)
    if err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=spotify&message=exchange_failed")
        return
    }
    if err := h.oauthService.StoreToken(userID, "spotify", token); err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=spotify&message=store_failed")
        return
    }

    var returnTo string
    if len(parts) >= 4 {
        encJoined := strings.Join(parts[3:], "_")
        if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) }
    }
    if returnTo != "" { c.Redirect(http.StatusTemporaryRedirect, returnTo); return }
    if isMobile && h.config.Public.OAuthPublicBase != "" {
        c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/connections?status=success&service=spotify", h.config.Public.OAuthPublicBase))
        return
    }
    c.Redirect(http.StatusTemporaryRedirect, "http://localhost:8081/connections?status=success&service=spotify")
}

func (h *OAuthConnectionsHandler) ConnectLinkedIn(c *gin.Context) {
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
        return
    }

    platform := strings.ToLower(c.Query("platform"))
    returnTo := strings.TrimSpace(c.Query("return"))
    redirect := h.config.OAuth.LinkedIn.RedirectURL
    if platform == "mobile" || strings.Contains(c.Request.Referer(), "ngrok") || strings.Contains(c.Request.Host, "ngrok") {
        if h.config.OAuth.LinkedIn.RedirectURLMobile != "" {
            redirect = h.config.OAuth.LinkedIn.RedirectURLMobile
        }
    }

    userIDStr := userID.(uuid.UUID).String()
    state := uuid.New().String() + ":" + userIDStr
    if platform == "mobile" {
        state += ":mobile"
    }
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state += ":" + enc
    }

    storeLinkedInState(state, userIDStr)
    log.Printf("[LinkedIn] Stored state %s for user %s", state, userIDStr)

    oauthConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.LinkedIn.ClientID,
        ClientSecret: h.config.OAuth.LinkedIn.ClientSecret,
        RedirectURL:  redirect,
        Scopes: []string{
            "openid",
            "profile",
            "email",
            "w_member_social",
        },
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://www.linkedin.com/oauth/v2/authorization",
            TokenURL: "https://www.linkedin.com/oauth/v2/accessToken",
        },
    }

    url := oauthConfig.AuthCodeURL(state)
    c.JSON(http.StatusOK, gin.H{"auth_url": url})
}

func (h *OAuthConnectionsHandler) LinkedInCallback(c *gin.Context) {
    state := c.Query("state")
    code := c.Query("code")

    log.Printf("[LinkedIn] Callback received - state: %s, code: %s", state, code[:20]+"...")

    // Retrieve userID from memory storage
    userIDStr, ok := popLinkedInState(state)
    if !ok {
        log.Printf("[LinkedIn] Invalid or expired state: %s", state)
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid state parameter", "details": "State not found or expired"})
        return
    }

    log.Printf("[LinkedIn] Valid state found for user: %s", userIDStr)

    userID, err := uuid.Parse(userIDStr)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
        return
    }

    parts := strings.Split(state, ":")
    isMobile := false
    if len(parts) >= 3 && parts[2] == "mobile" { isMobile = true }
    if !isMobile && (strings.Contains(c.Request.Referer(), "ngrok") || strings.Contains(c.Request.Host, "ngrok")) {
        isMobile = true
    }
    redirect := h.config.OAuth.LinkedIn.RedirectURL
    if isMobile && h.config.OAuth.LinkedIn.RedirectURLMobile != "" {
        redirect = h.config.OAuth.LinkedIn.RedirectURLMobile
    }

    oauthConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.LinkedIn.ClientID,
        ClientSecret: h.config.OAuth.LinkedIn.ClientSecret,
        RedirectURL:  redirect,
        Scopes: []string{
            "openid",
            "profile",
            "email",
            "w_member_social",
        },
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://www.linkedin.com/oauth/v2/authorization",
            TokenURL: "https://www.linkedin.com/oauth/v2/accessToken",
        },
    }

    token, err := oauthConfig.Exchange(c.Request.Context(), code)
    if err != nil {
        fmt.Printf("[OAuth LinkedIn] Failed to exchange token: %v\n", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to exchange token"})
        return
    }

    fmt.Printf("[OAuth LinkedIn] Token received, expires at: %v\n", token.Expiry)

    if err := h.oauthService.StoreToken(userID, "linkedin", token); err != nil {
        fmt.Printf("[OAuth LinkedIn] Failed to store token: %v\n", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store token"})
        return
    }

    fmt.Printf("[OAuth LinkedIn] ✓ Token stored successfully for user %s\n", userID)

    c.SetCookie("oauth_state", "", -1, "/", "", false, true)
    c.SetCookie("oauth_user_id", "", -1, "/", "", false, true)

    var returnTo string
    if len(parts) >= 4 {
        enc := strings.Join(parts[3:], ":")
        if dec, err := base64.RawURLEncoding.DecodeString(enc); err == nil { returnTo = string(dec) }
    }
    if returnTo != "" {
        c.Redirect(http.StatusTemporaryRedirect, returnTo)
        return
    }
    if isMobile && h.config.Public.OAuthPublicBase != "" {
        c.Redirect(http.StatusTemporaryRedirect, h.config.Public.OAuthPublicBase+"/connections?status=success&service=linkedin")
        return
    }
    c.Redirect(http.StatusTemporaryRedirect, h.config.Client.WebBaseURL+"/connections?status=success&service=linkedin")
}

func (h *OAuthConnectionsHandler) ConnectTwitch(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

    platform := c.Query("platform")
    returnTo := strings.TrimSpace(c.Query("return"))
    redirect := h.config.OAuth.Twitch.RedirectURL
    if platform == "mobile" && h.config.OAuth.Twitch.RedirectURLMobile != "" {
        redirect = h.config.OAuth.Twitch.RedirectURLMobile
    }

    twitchConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.Twitch.ClientID,
        ClientSecret: h.config.OAuth.Twitch.ClientSecret,
        RedirectURL:  redirect,
        Scopes: []string{
            "user:read:email",
            "user:read:follows",
            "channel:read:subscriptions",
            "moderator:manage:chat_messages",
            "channel:manage:broadcast",
            "clips:edit",
        },
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://id.twitch.tv/oauth2/authorize",
            TokenURL: "https://id.twitch.tv/oauth2/token",
        },
    }

    suf := ""
    if platform == "mobile" { suf = "_mobile" }
	state := fmt.Sprintf("%s_%s%s", userID.(uuid.UUID).String(), "twitch", suf)
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state = state + "_" + enc
    }
    url := twitchConfig.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.SetAuthURLParam("force_verify", "true"))
	c.JSON(http.StatusOK, gin.H{"auth_url": url})
}

func (h *OAuthConnectionsHandler) TwitchCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
    if code == "" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=twitch&message=no_code")
		return
	}
    if state == "" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=twitch&message=no_state")
		return
	}

    parts := strings.Split(state, "_")
    if len(parts) < 2 || parts[1] != "twitch" {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=twitch&message=invalid_state")
        return
    }
	userID, err := uuid.Parse(parts[0])
	if err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=twitch&message=invalid_user")
		return
	}

    isMobile := len(parts) >= 3 && parts[2] == "mobile"
    redirect := h.config.OAuth.Twitch.RedirectURL
    if isMobile && h.config.OAuth.Twitch.RedirectURLMobile != "" {
        redirect = h.config.OAuth.Twitch.RedirectURLMobile
    }

    twitchConfig := &oauth2.Config{
        ClientID:     h.config.OAuth.Twitch.ClientID,
        ClientSecret: h.config.OAuth.Twitch.ClientSecret,
        RedirectURL:  redirect,
        Scopes: []string{
            "user:read:email",
            "user:read:follows",
            "channel:read:subscriptions",
            "moderator:manage:chat_messages",
            "channel:manage:broadcast",
            "clips:edit",
        },
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://id.twitch.tv/oauth2/authorize",
            TokenURL: "https://id.twitch.tv/oauth2/token",
        },
    }

    token, err := twitchConfig.Exchange(c.Request.Context(), code)
    if err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=twitch&message=exchange_failed")
        return
    }

    fmt.Printf("[OAuth twitch] Token received. Expires at: %v\n", token.Expiry)

    if err := h.oauthService.StoreToken(userID, "twitch", token); err != nil {
        base := "http://localhost:8081"
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=twitch&message=store_failed")
        return
    }

    fmt.Println("[OAuth twitch] ✓ Token stored successfully")

    var returnTo string
    if len(parts) >= 4 {
        encJoined := strings.Join(parts[3:], "_")
        if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) }
    }
    if returnTo != "" { c.Redirect(http.StatusTemporaryRedirect, returnTo); return }
    if isMobile && h.config.Public.OAuthPublicBase != "" {
        c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/connections?status=success&service=twitch", h.config.Public.OAuthPublicBase))
        return
    }
    c.Redirect(http.StatusTemporaryRedirect, "http://localhost:8081/connections?status=success&service=twitch")
}

// ConnectDribbble initiates the Dribbble OAuth flow
func (h *OAuthConnectionsHandler) ConnectDribbble(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
    // Determine redirect URL based on platform / environment
    redirectURL := h.config.OAuth.Dribbble.RedirectURL
    platform := strings.ToLower(c.Query("platform"))
    isMobile := platform == "mobile" || c.Query("mobile") == "true" ||
        strings.Contains(c.Request.Referer(), "ngrok") || strings.Contains(c.Request.Host, "ngrok")
    if isMobile {
        if h.config.OAuth.Dribbble.RedirectURLMobile != "" {
            redirectURL = h.config.OAuth.Dribbble.RedirectURLMobile
        }
    }

    // Pick appropriate client credentials
    clientID := h.config.OAuth.Dribbble.ClientID
    clientSecret := h.config.OAuth.Dribbble.ClientSecret
    if isMobile {
        if h.config.OAuth.Dribbble.MobileClientID != "" {
            clientID = h.config.OAuth.Dribbble.MobileClientID
        }
        if h.config.OAuth.Dribbble.MobileClientSecret != "" {
            clientSecret = h.config.OAuth.Dribbble.MobileClientSecret
        }
    }

    oauthConfig := &oauth2.Config{
        ClientID:     clientID,
        ClientSecret: clientSecret,
        RedirectURL:  redirectURL,
        Scopes:       []string{"public", "upload"},
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://dribbble.com/oauth/authorize",
            TokenURL: "https://dribbble.com/oauth/token",
        },
    }

    returnTo := strings.TrimSpace(c.Query("return"))
    state := uuid.New().String() + ":" + userID.(uuid.UUID).String()
    if isMobile {
        state += ":mobile"
    }
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state += ":" + enc
    }

    authURL := oauthConfig.AuthCodeURL(
        state,
        oauth2.AccessTypeOffline,
        oauth2.SetAuthURLParam("prompt", "consent"),
        oauth2.SetAuthURLParam("approval_prompt", "force"),
        oauth2.SetAuthURLParam("force_reapprove", "true"),
    )

	fmt.Printf("[Dribbble OAuth] Initiating connection for user %s\n", userID.(uuid.UUID).String())
	fmt.Printf("[Dribbble OAuth] Auth URL: %s\n", authURL)

	c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

// DribbbleCallback handles the Dribbble OAuth callback
func (h *OAuthConnectionsHandler) DribbbleCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
    if code == "" || state == "" {
		errorMsg := c.Query("error")
		if errorMsg == "" {
			errorMsg = "Missing code or state parameter"
		}
		fmt.Printf("[Dribbble OAuth] Error: %s\n", errorMsg)
		c.Redirect(http.StatusFound, fmt.Sprintf("%s/connections?status=error&service=dribbble&message=%s", h.config.Client.WebBaseURL, errorMsg))
		return
	}

    // Extract user ID from state
    parts := strings.Split(state, ":")
    if len(parts) < 2 {
        fmt.Printf("[Dribbble OAuth] Invalid state format\n")
        c.Redirect(http.StatusFound, fmt.Sprintf("%s/connections?status=error&service=dribbble&message=Invalid state", h.config.Client.WebBaseURL))
        return
    }

	userID, err := uuid.Parse(parts[1])
	if err != nil {
		fmt.Printf("[Dribbble OAuth] Invalid user ID in state: %v\n", err)
		c.Redirect(http.StatusFound, fmt.Sprintf("%s/connections?status=error&service=dribbble&message=Invalid user ID", h.config.Client.WebBaseURL))
		return
	}

    // Determine redirect URL based on state/referrer
    redirectURL := h.config.OAuth.Dribbble.RedirectURL
    // Parse state: random:userID[:mobile][:returnB64]
    isMobile := false
    if len(parts) >= 3 && parts[2] == "mobile" {
        isMobile = true
    }
    if !isMobile && (strings.Contains(c.Request.Referer(), "ngrok") || strings.Contains(c.Request.Host, "ngrok")) {
        isMobile = true
    }
    if isMobile {
        redirectURL = h.config.OAuth.Dribbble.RedirectURLMobile
    }

    // Pick credentials matching the flow used
    clientID := h.config.OAuth.Dribbble.ClientID
    clientSecret := h.config.OAuth.Dribbble.ClientSecret
    if isMobile {
        if h.config.OAuth.Dribbble.MobileClientID != "" {
            clientID = h.config.OAuth.Dribbble.MobileClientID
        }
        if h.config.OAuth.Dribbble.MobileClientSecret != "" {
            clientSecret = h.config.OAuth.Dribbble.MobileClientSecret
        }
    }

    oauthConfig := &oauth2.Config{
        ClientID:     clientID,
        ClientSecret: clientSecret,
        RedirectURL:  redirectURL,
        Scopes:       []string{"public", "upload"},
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://dribbble.com/oauth/authorize",
            TokenURL: "https://dribbble.com/oauth/token",
        },
    }

	// Exchange code for token
	token, err := oauthConfig.Exchange(c.Request.Context(), code)
	if err != nil {
		fmt.Printf("[Dribbble OAuth] Token exchange failed: %v\n", err)
		c.Redirect(http.StatusFound, fmt.Sprintf("%s/connections?status=error&service=dribbble&message=Token exchange failed", h.config.Client.WebBaseURL))
		return
	}

	fmt.Printf("[Dribbble OAuth] Token received for user %s\n", userID.String())
	fmt.Printf("[Dribbble OAuth] Token expires at: %s\n", token.Expiry.Format("2006-01-02 15:04:05"))

	// Store the token
	if err := h.oauthService.StoreToken(userID, "dribbble", token); err != nil {
		fmt.Printf("[Dribbble OAuth] Failed to store token: %v\n", err)
		c.Redirect(http.StatusFound, fmt.Sprintf("%s/connections?status=error&service=dribbble&message=Failed to store token", h.config.Client.WebBaseURL))
		return
	}

	fmt.Printf("[Dribbble OAuth] ✓ Token stored successfully for user %s\n", userID.String())

    // If a return URL was embedded, prefer it (for mobile AuthSession)
    var returnTo string
    if len(parts) >= 4 {
        enc := strings.Join(parts[3:], ":")
        if dec, err := base64.RawURLEncoding.DecodeString(enc); err == nil {
            returnTo = string(dec)
        }
    }
    if returnTo != "" {
        c.Redirect(http.StatusTemporaryRedirect, returnTo)
        return
    }
    // Fallback: redirect to appropriate connections page
    if isMobile && h.config.Public.OAuthPublicBase != "" {
        c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/connections?status=success&service=dribbble", h.config.Public.OAuthPublicBase))
        return
    }
    c.Redirect(http.StatusTemporaryRedirect, fmt.Sprintf("%s/connections?status=success&service=dribbble", h.config.Client.WebBaseURL))
}

func (h *OAuthConnectionsHandler) ConnectReddit(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

    redirectURL := h.config.OAuth.Reddit.RedirectURL
    platform := strings.ToLower(c.Query("platform"))
    if platform == "mobile" || strings.Contains(c.Request.Referer(), "ngrok") || strings.Contains(c.Request.Host, "ngrok") {
        if h.config.OAuth.Reddit.RedirectURLMobile != "" {
            redirectURL = h.config.OAuth.Reddit.RedirectURLMobile
        }
    }

    oauthCfg := &oauth2.Config{
        ClientID:     h.config.OAuth.Reddit.ClientID,
        ClientSecret: h.config.OAuth.Reddit.ClientSecret,
        RedirectURL:  redirectURL,
        Scopes:       []string{"identity", "submit", "read", "privatemessages", "vote"},
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://www.reddit.com/api/v1/authorize",
            TokenURL: "https://www.reddit.com/api/v1/access_token",
        },
    }

	state := userID.(uuid.UUID).String()
	authURL := oauthCfg.AuthCodeURL(state, oauth2.SetAuthURLParam("duration", "permanent"))

	fmt.Printf("[Reddit] Redirecting user %s to Reddit OAuth\n", userID)
	c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

// RedditCallback gère le callback OAuth Reddit
func (h *OAuthConnectionsHandler) RedditCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")

	if code == "" || state == "" {
		fmt.Println("[Reddit] Missing code or state in callback")
		c.Redirect(http.StatusFound, h.config.Client.WebBaseURL+"/connections?status=error&service=reddit")
		return
	}

	userID, err := uuid.Parse(state)
	if err != nil {
		fmt.Printf("[Reddit] Invalid state: %v\n", err)
		c.Redirect(http.StatusFound, h.config.Client.WebBaseURL+"/connections?status=error&service=reddit")
		return
	}

    // Use the same redirect URL that was used to start the flow
    cbRedirect := h.config.OAuth.Reddit.RedirectURL
    if strings.Contains(c.Request.Referer(), "ngrok") || strings.Contains(c.Request.Host, "ngrok") {
        if h.config.OAuth.Reddit.RedirectURLMobile != "" {
            cbRedirect = h.config.OAuth.Reddit.RedirectURLMobile
        }
    }

    oauthCfg := &oauth2.Config{
        ClientID:     h.config.OAuth.Reddit.ClientID,
        ClientSecret: h.config.OAuth.Reddit.ClientSecret,
        RedirectURL:  cbRedirect,
        Scopes:       []string{"identity", "submit", "read", "privatemessages", "vote"},
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://www.reddit.com/api/v1/authorize",
            TokenURL: "https://www.reddit.com/api/v1/access_token",
        },
    }

	// Reddit exige l'authentification Basic pour l'échange de token
	ctx := c.Request.Context()
	token, err := oauthCfg.Exchange(ctx, code)
	if err != nil {
		fmt.Printf("[Reddit] Token exchange failed: %v\n", err)
		c.Redirect(http.StatusFound, h.config.Client.WebBaseURL+"/connections?status=error&service=reddit")
		return
	}

	fmt.Printf("[Reddit] ✓ Token obtained for user %s\n", userID)

	// Stocker le token
	if err := h.oauthService.StoreToken(userID, "reddit", token); err != nil {
		fmt.Printf("[Reddit] Failed to store token: %v\n", err)
		c.Redirect(http.StatusFound, h.config.Client.WebBaseURL+"/connections?status=error&service=reddit")
		return
	}

	fmt.Printf("[Reddit] ✓ Connection successful for user %s\n", userID)
	c.Redirect(http.StatusFound, h.config.Client.WebBaseURL+"/connections?status=success&service=reddit")
}

func (h *OAuthConnectionsHandler) DisconnectService(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	serviceName := c.Param("service")
	if serviceName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Service name required"})
		return
	}

	if err := h.oauthService.RevokeToken(userID.(uuid.UUID), serviceName); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to disconnect service"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": fmt.Sprintf("%s account disconnected successfully", serviceName)})
}

func (h *OAuthConnectionsHandler) CheckConnection(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	serviceName := c.Param("service")
	if serviceName == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Service name required"})
		return
	}
	hasToken := h.oauthService.HasToken(userID.(uuid.UUID), serviceName)
	c.JSON(http.StatusOK, gin.H{"connected": hasToken})
}

func (h *OAuthConnectionsHandler) ConnectTodoist(c *gin.Context) {
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
        return
    }

    platform := c.Query("platform")
    returnTo := strings.TrimSpace(c.Query("return"))
    redirect := h.config.OAuth.Todoist.RedirectURL
    if platform == "mobile" && h.config.OAuth.Todoist.RedirectURLMobile != "" {
        redirect = h.config.OAuth.Todoist.RedirectURLMobile
    }

    if h.config.OAuth.Todoist.ClientID == "" || h.config.OAuth.Todoist.ClientSecret == "" {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Todoist credentials not configured"})
        return
    }

    clientID := h.config.OAuth.Todoist.ClientID
    clientSecret := h.config.OAuth.Todoist.ClientSecret
    if platform == "mobile" {
        if h.config.OAuth.Todoist.MobileClientID != "" { clientID = h.config.OAuth.Todoist.MobileClientID }
        if h.config.OAuth.Todoist.MobileClientSecret != "" { clientSecret = h.config.OAuth.Todoist.MobileClientSecret }
    }

    oauthConfig := &oauth2.Config{
        ClientID:     clientID,
        ClientSecret: clientSecret,
        RedirectURL:  redirect,
        Scopes:       []string{"data:read_write"},
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://todoist.com/oauth/authorize",
            TokenURL: "https://todoist.com/oauth/access_token",
        },
    }

    suf := ""
    if platform == "mobile" { suf = "_mobile" }
    state := fmt.Sprintf("%s_%s%s", userID.(uuid.UUID).String(), "todoist", suf)
    if returnTo != "" {
        enc := base64.RawURLEncoding.EncodeToString([]byte(returnTo))
        state = state + "_" + enc
    }

    authURL := oauthConfig.AuthCodeURL(state)
    fmt.Printf("[Todoist OAuth] Auth URL (platform=%s): %s\n", platform, authURL)
    c.JSON(http.StatusOK, gin.H{"auth_url": authURL})
}

func (h *OAuthConnectionsHandler) TodoistCallback(c *gin.Context) {
    code := c.Query("code")
    state := c.Query("state")
    if code == "" || state == "" {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" {
            base = h.config.Public.OAuthPublicBase
        }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=todoist&message=missing_params")
        return
    }

    parts := strings.Split(state, "_")
    if len(parts) < 2 || parts[1] != "todoist" {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=todoist&message=invalid_state")
        return
    }
    userID, err := uuid.Parse(parts[0])
    if err != nil {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=todoist&message=invalid_user")
        return
    }

    isMobile := len(parts) >= 3 && parts[2] == "mobile"
    redirectForExchange := h.config.OAuth.Todoist.RedirectURL
    if isMobile && h.config.OAuth.Todoist.RedirectURLMobile != "" {
        redirectForExchange = h.config.OAuth.Todoist.RedirectURLMobile
    }

    clientID := h.config.OAuth.Todoist.ClientID
    clientSecret := h.config.OAuth.Todoist.ClientSecret
    if isMobile {
        if h.config.OAuth.Todoist.MobileClientID != "" { clientID = h.config.OAuth.Todoist.MobileClientID }
        if h.config.OAuth.Todoist.MobileClientSecret != "" { clientSecret = h.config.OAuth.Todoist.MobileClientSecret }
    }

    todoistConfig := &oauth2.Config{
        ClientID:     clientID,
        ClientSecret: clientSecret,
        RedirectURL:  redirectForExchange,
        Scopes:       []string{"data:read_write"},
        Endpoint: oauth2.Endpoint{
            AuthURL:  "https://todoist.com/oauth/authorize",
            TokenURL: "https://todoist.com/oauth/access_token",
        },
    }

    token, err := todoistConfig.Exchange(c.Request.Context(), code)
    if err != nil {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=todoist&message=exchange_failed")
        return
    }

    if err := h.oauthService.StoreToken(userID, "todoist", token); err != nil {
        base := h.config.Client.WebBaseURL
        if strings.Contains(c.Request.Host, "ngrok") && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
        c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=error&service=todoist&message=store_failed")
        return
    }

    var returnTo string
    if isMobile {
        if len(parts) >= 4 {
            encJoined := strings.Join(parts[3:], "_")
            if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) }
        }
    } else {
        if len(parts) >= 3 {
            encJoined := strings.Join(parts[2:], "_")
            if dec, err := base64.RawURLEncoding.DecodeString(encJoined); err == nil { returnTo = string(dec) }
        }
    }
    if returnTo != "" {
        c.Redirect(http.StatusTemporaryRedirect, returnTo)
        return
    }
    base := h.config.Client.WebBaseURL
    if isMobile && h.config.Public.OAuthPublicBase != "" { base = h.config.Public.OAuthPublicBase }
    c.Redirect(http.StatusTemporaryRedirect, base+"/connections?status=success&service=todoist")
}

func (h *OAuthConnectionsHandler) GetTodoistProjects(c *gin.Context) {
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
        return
    }

    token, err := h.oauthService.GetToken(userID.(uuid.UUID), "todoist")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Todoist not connected"})
        return
    }

    connector := connectors.NewTodoistConnector(token.AccessToken)
    projects, err := connector.GetProjects()
    if err != nil {
        log.Printf("Error fetching Todoist projects: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch projects"})
        return
    }

    result := make([]map[string]interface{}, 0, len(projects))
    for _, p := range projects {
        result = append(result, map[string]interface{}{
            "id":    p.ID,
            "name":  p.Name,
            "color": p.Color,
        })
    }

    c.JSON(http.StatusOK, gin.H{"projects": result})
}

func (h *OAuthConnectionsHandler) GetTodoistTasks(c *gin.Context) {
    userID, exists := c.Get("user_id")
    if !exists {
        c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
        return
    }

    token, err := h.oauthService.GetToken(userID.(uuid.UUID), "todoist")
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "Todoist not connected"})
        return
    }

    projectID := c.Query("project_id")
    connector := connectors.NewTodoistConnector(token.AccessToken)
    tasks, err := connector.GetTasks(projectID)
    if err != nil {
        log.Printf("Error fetching Todoist tasks: %v", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch tasks"})
        return
    }

    result := make([]map[string]interface{}, 0, len(tasks))
    for _, t := range tasks {
        if !t.IsCompleted {
            result = append(result, map[string]interface{}{
                "id":          t.ID,
                "content":     t.Content,
                "description": t.Description,
                "project_id":   t.ProjectID,
                "due_date":    t.Due,
            })
        }
    }

    c.JSON(http.StatusOK, gin.H{"tasks": result})
}
