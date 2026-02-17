package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"area-server/internal/connectors"
	"area-server/internal/database"
	"area-server/internal/models"
	"area-server/internal/config"

	"github.com/google/uuid"
	"golang.org/x/oauth2"
	google "golang.org/x/oauth2/google"
	msazure "golang.org/x/oauth2/microsoft"
)

var _ = google.Endpoint

type HookService struct {
	ctx          context.Context
	cancel       context.CancelFunc
	oauthService *OAuthService
	cfg          *config.Config
}

func NewHookService() *HookService {
	ctx, cancel := context.WithCancel(context.Background())
	cfg, _ := config.Load()
	return &HookService{
		ctx:          ctx,
		cancel:       cancel,
		oauthService: NewOAuthService(),
		cfg:          cfg,
	}
}

func (h *HookService) Start() {
	log.Println("Starting hook service...")

	go h.startTimerHooks()
	go h.startWebhookHooks()
	go h.startPollingHooks()
}

func (h *HookService) Stop() {
	log.Println("Stopping hook service...")
	h.cancel()
}

func (h *HookService) startTimerHooks() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-h.ctx.Done():
			return
		case <-ticker.C:
			h.checkTimerHooks()
		}
	}
}

func (h *HookService) startWebhookHooks() {
	log.Println("Webhook hooks service started")
}

func (h *HookService) startPollingHooks() {
	interval := time.Duration(h.cfg.Hooks.PollingIntervalSeconds) * time.Second
	if interval <= 0 {
		interval = 30 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-h.ctx.Done():
			return
		case <-ticker.C:
			h.checkPollingHooks()
		}
	}
}

func (h *HookService) checkTimerHooks() {
	var areas []models.Area
	if err := database.DB.Where("is_active = ?", true).
		Preload("Action").
		Preload("Reaction").
		Preload("Action.Service").
		Preload("Reaction.Service").
		Find(&areas).Error; err != nil {
		log.Printf("Error fetching areas for timer hooks: %v", err)
		return
	}

	for _, area := range areas {
		if area.Action.Service.Name == "timer" {
			h.checkTimerArea(area)
		}
	}
}

func (h *HookService) checkPollingHooks() {
	var areas []models.Area
	if err := database.DB.Where("is_active = ?", true).
		Preload("Action").
		Preload("Reaction").
		Preload("Action.Service").
		Preload("Reaction.Service").
		Find(&areas).Error; err != nil {
		log.Printf("Error fetching areas for polling hooks: %v", err)
		return
	}

	for _, area := range areas {
		if area.Action.Service.Name != "timer" {
			h.checkPollingArea(area)
		}
	}
}

func (h *HookService) checkTimerArea(area models.Area) {
    var hook models.Hook
    if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
        log.Printf("No hook found for area %s: %v", area.ID, err)
        return
    }

    var params map[string]interface{}
    if err := json.Unmarshal(hook.Params, &params); err != nil {
        log.Printf("Failed to parse hook parameters: %v", err)
        return
    }

    lastTrigger := time.Now().Add(-24 * time.Hour)
    if hook.LastChecked != nil {
        lastTrigger = *hook.LastChecked
    }

    triggered, err := connectors.ExecuteTimerAction(area.Action.Name, params, lastTrigger)
    if err != nil {
        log.Printf("Timer action failed: %v", err)
        return
    }

    now := time.Now()
    hook.NextCheck = computeNextTimerRun(area.Action.Name, params, now)

    if triggered {
        h.TriggerArea(area, "Timer trigger activated")

        hook.LastChecked = &now
    }
    database.DB.Save(&hook)
}

func computeNextTimerRun(actionName string, params map[string]interface{}, ref time.Time) time.Time {
    asInt := func(v interface{}) (int, bool) {
        switch x := v.(type) {
        case int:
            return x, true
        case int64:
            return int(x), true
        case float64:
            return int(x), true
        case float32:
            return int(x), true
        default:
            return 0, false
        }
    }

    loc := ref.Location()
    switch actionName {
    case "daily_trigger":
        hour, _ := asInt(params["hour"])
        minute, _ := asInt(params["minute"])
        candidate := time.Date(ref.Year(), ref.Month(), ref.Day(), hour, minute, 0, 0, loc)
        if !candidate.After(ref) {
            candidate = candidate.Add(24 * time.Hour)
        }
        return candidate

    case "weekly_trigger":
        w, _ := asInt(params["weekday"])
        hour, _ := asInt(params["hour"])
        minute, _ := asInt(params["minute"])
        targetWeekday := time.Weekday(w)
        daysAhead := (int(targetWeekday) - int(ref.Weekday()) + 7) % 7
        candidate := time.Date(ref.Year(), ref.Month(), ref.Day(), hour, minute, 0, 0, loc).AddDate(0, 0, daysAhead)
        if !candidate.After(ref) {
            candidate = candidate.AddDate(0, 0, 7)
        }
        return candidate

    case "monthly_trigger":
        day, _ := asInt(params["day"])
        hour, _ := asInt(params["hour"])
        minute, _ := asInt(params["minute"])
        y, m := ref.Year(), ref.Month()
        lastDay := time.Date(y, m+1, 0, 0, 0, 0, 0, loc).Day()
        if day < 1 { day = 1 }
        if day > lastDay { day = lastDay }
        candidate := time.Date(y, m, day, hour, minute, 0, 0, loc)
        if !candidate.After(ref) {
            y2, m2 := ref.AddDate(0, 1, 0).Year(), ref.AddDate(0, 1, 0).Month()
            lastDay2 := time.Date(y2, m2+1, 0, 0, 0, 0, 0, loc).Day()
            if day > lastDay2 { day = lastDay2 }
            candidate = time.Date(y2, m2, day, hour, minute, 0, 0, loc)
        }
        return candidate
    }
    return ref.Add(time.Minute)
}

func (h *HookService) checkPollingArea(area models.Area) {
	switch area.Action.Service.Name {
	case "gmail":
		h.checkGoogleAction(area)
	case "google_calendar":
		h.checkCalendarAction(area)
	case "google_sheets":
		h.checkSheetsAction(area)
	case "google_drive":
		h.checkDriveAction(area)
	case "google_tasks":
		h.checkTasksAction(area)
	case "spotify":
		h.checkSpotifyAction(area)
	case "discord":
		h.checkDiscordAction(area)
	case "github":
		h.checkGitHubAction(area)
	case "weather":
		h.checkWeatherAction(area)
	case "outlook":
		h.checkOutlookAction(area)
	case "dropbox":
		h.checkDropboxAction(area)
	case "dribbble":
		h.checkDribbbleAction(area)
	case "x":
		h.checkXAction(area)
	case "notion":
		h.checkNotionAction(area)
	case "trello":
		h.checkTrelloAction(area)
	case "linkedin":
		h.checkLinkedInAction(area)
	case "twitch":
		h.checkTwitchAction(area)
	case "reddit":
		h.checkRedditAction(area)
	case "gitlab":
		h.checkGitLabAction(area)
	case "todoist":
		h.checkTodoistAction(area)
	default:
		log.Printf("Unknown service for polling: %s", area.Action.Service.Name)
	}
}

func (h *HookService) checkGoogleAction(area models.Area) {
	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
		log.Printf("No hook found for area %s: %v", area.ID, err)
		return
	}

	params := make(map[string]interface{})
	if len(hook.Params) > 0 {
		_ = json.Unmarshal(hook.Params, &params)
	}

	// Use GetTokenWithRefresh to auto-refresh expired Gmail tokens
	cfg, _ := config.Load()
	oauthCfg := &oauth2.Config{
		ClientID:     cfg.OAuth.Google.ClientID,
		ClientSecret: cfg.OAuth.Google.ClientSecret,
		RedirectURL:  cfg.OAuth.Google.RedirectURLOAuth,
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
			"https://www.googleapis.com/auth/tasks",
		},
		Endpoint: google.Endpoint,
	}
	token, err := h.oauthService.GetTokenWithRefresh(area.UserID, "gmail", oauthCfg)
	if err != nil {
		log.Printf("No Gmail token for user %s: %v", area.UserID, err)
		return
	}

	// If this is the first check (LastChecked is nil), initialize it without triggering
	if hook.LastChecked == nil {
		log.Printf("[Gmail] First check for area %s, initializing LastChecked without triggering", area.Name)
		now := time.Now()
		hook.LastChecked = &now
		database.DB.Save(&hook)
		return
	}

	triggered, err := connectors.ExecuteGmailAction(area.Action.Name, params, token, hook.LastChecked)
	if err != nil {
		log.Printf("Gmail action failed for area %s: %v", area.Name, err)
		return
	}
	if triggered {
		h.TriggerArea(area, "Gmail action triggered")
		now := time.Now()
		hook.LastChecked = &now
		database.DB.Save(&hook)
	}
}

func (h *HookService) checkCalendarAction(area models.Area) {
	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
		log.Printf("No hook found for area %s: %v", area.ID, err)
		return
	}

	params := make(map[string]interface{})
	if len(hook.Params) > 0 {
		_ = json.Unmarshal(hook.Params, &params)
	}

	// Use GetTokenWithRefresh to auto-refresh expired Gmail tokens
	cfg, _ := config.Load()
	oauthCfg := &oauth2.Config{
		ClientID:     cfg.OAuth.Google.ClientID,
		ClientSecret: cfg.OAuth.Google.ClientSecret,
		RedirectURL:  cfg.OAuth.Google.RedirectURLOAuth,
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
	token, err := h.oauthService.GetTokenWithRefresh(area.UserID, "gmail", oauthCfg)
	if err != nil {
		log.Printf("No Google token (stored as gmail) for user %s: %v", area.UserID, err)
		return
	}

	triggered, err := connectors.ExecuteCalendarAction(area.Action.Name, params, token)
	if err != nil {
		log.Printf("Calendar action failed for area %s: %v", area.Name, err)
		return
	}
	if triggered {
		if params == nil {
			params = make(map[string]interface{})
		}
		if pjson, merr := json.Marshal(params); merr == nil {
			hook.Params = pjson
		}

		h.TriggerArea(area, "Calendar action triggered")

		now := time.Now()
		hook.LastChecked = &now
		database.DB.Save(&hook)
	}
}

func (h *HookService) checkGitHubAction(area models.Area) {
    log.Printf("Checking GitHub action for area %s", area.Name)

    var hook models.Hook
    if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
        log.Printf("No hook found for area %s: %v", area.ID, err)
        return
    }

    params := make(map[string]interface{})
    if len(hook.Params) > 0 {
        _ = json.Unmarshal(hook.Params, &params)
    }

    // Add last check time to params
    if hook.LastChecked != nil {
        params["last_check"] = *hook.LastChecked
    } else {
        params["last_check"] = time.Now().Add(-1 * time.Minute)
    }

    token, err := h.oauthService.GetToken(area.UserID, "github")
    if err != nil {
        log.Printf("No OAuth token found for user %s and GitHub: %v", area.UserID, err)
        return
    }

    triggered, err := connectors.ExecuteGitHubAction(area.Action.Name, params, area.UserID.String(), token)
    if err != nil {
        log.Printf("Error checking GitHub action: %v", err)
        return
    }

    if triggered {
        log.Printf("GitHub action triggered for area %s", area.Name)
        h.TriggerArea(area, fmt.Sprintf("GitHub action '%s' triggered", area.Action.DisplayName))
    }

    // Update last checked time
    now := time.Now()
    hook.LastChecked = &now
    database.DB.Save(&hook)
}

func (h *HookService) checkWeatherAction(area models.Area) {
	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
		log.Printf("No hook found for area %s: %v", area.ID, err)
		return
	}

	params := make(map[string]interface{})
	if len(hook.Params) > 0 {
		if err := json.Unmarshal(hook.Params, &params); err != nil {
			log.Printf("Failed to parse hook params for area %s: %v", area.ID, err)
			return
		}
	}

	apiKey := os.Getenv("OPENWEATHER_API_KEY")
	if apiKey == "" {
		log.Printf("OPENWEATHER_API_KEY not set for area %s", area.Name)
		return
	}

	triggered, data, err := connectors.ExecuteWeatherAction(area.Action.Name, params, apiKey)
	if err != nil {
		log.Printf("Weather action failed for area %s: %v", area.Name, err)
		return
	}

	now := time.Now()
	hook.LastChecked = &now
	hook.NextCheck = now.Add(1 * time.Minute)
	database.DB.Save(&hook)

	if triggered {
		h.TriggerArea(area, fmt.Sprintf("Weather condition met: %v", data))
	}
}

func (h *HookService) checkDiscordAction(area models.Area) {
	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
		log.Printf("No hook found for area %s: %v", area.ID, err)
		return
	}

	params := make(map[string]interface{})
	if len(hook.Params) > 0 {
		if err := json.Unmarshal(hook.Params, &params); err != nil {
			log.Printf("Failed to parse hook params for area %s: %v", area.ID, err)
			return
		}
	}

	// Determine which token to use based on the action
	var discordToken string
	
	// Actions that require Bot Token
	botRequiredActions := map[string]bool{
		"new_message": true,
		"new_mention": true,
	}
	
	if botRequiredActions[area.Action.Name] {
		// Use Bot Token for actions that require it
		discordToken = os.Getenv("DISCORD_BOT_TOKEN")
		if discordToken == "" {
			log.Printf("[Discord] Bot Token required for action '%s' but DISCORD_BOT_TOKEN not set", area.Action.Name)
			return
		}
		log.Printf("[Discord] Using Bot Token for action '%s'", area.Action.Name)
	} else {
		// Use OAuth token for other actions (like user_joined_guild)
		tokenObj, err := h.oauthService.GetToken(area.UserID, "discord")
		if err != nil || tokenObj == nil {
			log.Printf("[Discord] OAuth token required for action '%s' but user %s has no Discord connection", area.Action.Name, area.UserID)
			return
		}
		discordToken = tokenObj.AccessToken
		log.Printf("[Discord] Using OAuth token for action '%s'", area.Action.Name)
	}

	triggered, err := connectors.ExecuteDiscordAction(area.Action.Name, params, area.UserID.String(), discordToken)
	if err != nil {
		log.Printf("Discord action failed for area %s: %v", area.Name, err)
		return
	}

	if triggered {
		h.TriggerArea(area, "Discord action triggered")
	}
	
	// Always update the hook with the latest params (including last_message_id)
	// This prevents triggering the same message multiple times
	updatedParams, err := json.Marshal(params)
	if err == nil {
		hook.Params = updatedParams
	}
	now := time.Now()
	hook.LastChecked = &now
	database.DB.Save(&hook)
}

func (h *HookService) TriggerArea(area models.Area, message string) {
    log.Printf("Triggering area: %s", area.Name)

    execution := models.AreaExecution{
        ID:         uuid.New(),
        AreaID:     area.ID,
        Status:     "success",
        Message:    message,
        ExecutedAt: time.Now(),
        CreatedAt:  time.Now(),
    }

    if area.Reaction.Service.Name == "timer" {
        var hook models.Hook
        if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err == nil {
            if len(hook.ReactionParams) > 0 {
                params := map[string]interface{}{}
                if err := json.Unmarshal(hook.ReactionParams, &params); err == nil {
                    if area.Reaction.Name == "send_notification" {
                        if m, ok := params["message"].(string); ok && m != "" {
                            execution.Message = "Timer notification: " + m
                        }
                    } else if area.Reaction.Name == "log_event" {
                        if ev, ok := params["event"].(string); ok && ev != "" {
                            execution.Message = "Timer event: " + ev
                        }
                    }
                }
            }
        }
    }

    if area.Reaction.Service.Name == "weather" {
        var hook models.Hook
        if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err == nil {
            if len(hook.ReactionParams) > 0 {
                params := map[string]interface{}{}
                if err := json.Unmarshal(hook.ReactionParams, &params); err == nil {
                    if area.Reaction.Name == "send_weather_alert" {
                        city, _ := params["city"].(string)
                        msg, _ := params["message"].(string)
                        if city != "" && msg != "" {
                            execution.Message = fmt.Sprintf("Alerte météo pour %s : %s", city, msg)
                        } else if city != "" {
                            execution.Message = fmt.Sprintf("Alerte météo pour %s", city)
                        } else if msg != "" {
                            execution.Message = fmt.Sprintf("Alerte météo : %s", msg)
                        } else {
                        }
                        if city != "" {
                            if apiKey := os.Getenv("OPENWEATHER_API_KEY"); apiKey != "" {
                                if w, err := connectors.NewWeatherConnector(apiKey).GetWeatherByCity(city); err == nil && w != nil && len(w.Weather) > 0 {
                                    execution.Message = fmt.Sprintf("%s — %.1f°C, %s", execution.Message, w.Main.Temp, w.Weather[0].Description)
                                }
                            }
                        }
                    } else if area.Reaction.Name == "get_weather_info" {
                        if city, ok := params["city"].(string); ok && city != "" {
                            execution.Message = fmt.Sprintf("Infos météo pour %s", city)
                            if apiKey := os.Getenv("OPENWEATHER_API_KEY"); apiKey != "" {
                                if w, err := connectors.NewWeatherConnector(apiKey).GetWeatherByCity(city); err == nil && w != nil && len(w.Weather) > 0 {
                                    execution.Message = fmt.Sprintf("%s — %.1f°C, %s", execution.Message, w.Main.Temp, w.Weather[0].Description)
                                }
                            }
                        }
                    }
                }
            }
        }
    }

    if err := h.executeReaction(area); err != nil {
        execution.Status = "failed"
        execution.Error = err.Error()
        log.Printf("Failed to execute reaction for area %s: %v", area.Name, err)
    }

	if err := database.DB.Create(&execution).Error; err != nil {
		log.Printf("Failed to save execution record: %v", err)
	}

	area.TriggerCount++
	now := time.Now()
	area.LastTriggered = &now
	if err := database.DB.Save(&area).Error; err != nil {
		log.Printf("Failed to update area trigger count: %v", err)
	}
}

func (h *HookService) executeReaction(area models.Area) error {
	log.Printf("Executing reaction: %s for service: %s", area.Reaction.Name, area.Reaction.Service.Name)

	var token *oauth2.Token
	var err error

	if area.Reaction.Service.Name != "timer" && area.Reaction.Service.Name != "weather" {
		if area.Reaction.Service.Name == "outlook" {
			cfg, _ := config.Load()
			oauthCfg := &oauth2.Config{
				ClientID:     cfg.OAuth.Microsoft.ClientID,
				ClientSecret: cfg.OAuth.Microsoft.ClientSecret,
				RedirectURL:  cfg.OAuth.Microsoft.RedirectURL,
				Scopes: []string{
					"offline_access",
					"https://graph.microsoft.com/User.Read",
					"https://graph.microsoft.com/Mail.Read",
					"https://graph.microsoft.com/Mail.Send",
					"https://graph.microsoft.com/Calendars.Read",
					"https://graph.microsoft.com/Calendars.ReadWrite",
				},
				Endpoint: msazure.AzureADEndpoint(cfg.OAuth.Microsoft.Tenant),
			}
			token, err = h.oauthService.GetTokenWithRefresh(area.UserID, "outlook", oauthCfg)
		} else {
			serviceName := area.Reaction.Service.Name
            if serviceName == "google_calendar" || serviceName == "google_sheets" || 
               serviceName == "google_drive" || 
               serviceName == "google_tasks" || serviceName == "google" {
				serviceName = "gmail"
			}
			
			// Use GetTokenWithRefresh for Gmail/Google services to auto-refresh expired tokens
			if serviceName == "gmail" || serviceName == "google" {
				cfg, _ := config.Load()
				oauthCfg := &oauth2.Config{
					ClientID:     cfg.OAuth.Google.ClientID,
					ClientSecret: cfg.OAuth.Google.ClientSecret,
					RedirectURL:  cfg.OAuth.Google.RedirectURLOAuth,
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
				token, err = h.oauthService.GetTokenWithRefresh(area.UserID, serviceName, oauthCfg)
			} else {
				token, err = h.oauthService.GetToken(area.UserID, serviceName)
			}
		}
		if err != nil {
			log.Printf("No OAuth token found for user %s and service %s: %v", area.UserID, area.Reaction.Service.Name, err)
			return fmt.Errorf("please connect your %s account to use this reaction", area.Reaction.Service.Name)
		}
	}

	params := make(map[string]interface{})
	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err == nil && len(hook.ReactionParams) > 0 {
		_ = json.Unmarshal(hook.ReactionParams, &params)
	}

	switch area.Reaction.Service.Name {
	case "discord":
		discordToken := ""
		if envToken := os.Getenv("DISCORD_BOT_TOKEN"); envToken != "" {
			discordToken = envToken
		} else if token != nil {
			discordToken = token.AccessToken
		}
		return connectors.ExecuteDiscordReaction(area.Reaction.Name, params, area.UserID.String(), discordToken)
	case "github":
		return connectors.ExecuteGitHubReaction(area.Reaction.Name, params, area.UserID.String(), token)
	case "google", "gmail":
		return connectors.ExecuteGmailReaction(area.Reaction.Name, params, token)
	case "google_calendar":
		return connectors.ExecuteCalendarReaction(area.Reaction.Name, params, token)
	case "google_sheets":
		return connectors.ExecuteSheetsReaction(area.Reaction.Name, params, token)
	case "google_drive":
		return connectors.ExecuteDriveReaction(area.Reaction.Name, params, token)
	case "google_tasks":
		return connectors.ExecuteTasksReaction(area.Reaction.Name, params, token)
	case "spotify":
		return connectors.ExecuteSpotifyReaction(area.Reaction.Name, params, token)
	case "outlook":
		return connectors.ExecuteOutlookReaction(area.Reaction.Name, params, token)
	case "dropbox":
		return connectors.ExecuteDropboxReaction(area.Reaction.Name, params, token)
	case "notion":
		return connectors.ExecuteNotionReaction(area.Reaction.Name, params, token, h.cfg.OAuth.Notion.APIBase, h.cfg.OAuth.Notion.Version)
	case "linkedin":
		return connectors.ExecuteLinkedInReaction(area.Reaction.Name, params, area.UserID.String(), token.AccessToken)
	case "timer":
		return connectors.ExecuteTimerReaction(area.Reaction.Name, params)
	case "weather":
		apiKey := os.Getenv("OPENWEATHER_API_KEY")
		if apiKey == "" {
			return fmt.Errorf("OPENWEATHER_API_KEY not configured")
		}
		_, err := connectors.ExecuteWeatherReaction(area.Reaction.Name, params, apiKey)
		return err
	case "twitch":
		return connectors.ExecuteTwitchReaction(area.Reaction.Name, params, area.UserID.String(), token.AccessToken, h.cfg.OAuth.Twitch.ClientID)
	case "reddit":
		return connectors.ExecuteRedditReaction(area.Reaction.Name, params, area.UserID.String(), token.AccessToken, nil)
	case "x":
		return connectors.ExecuteXReaction(area.Reaction.Name, params, token, h.cfg.OAuth.X.APIBase)
	case "trello":
		return connectors.ExecuteTrelloReaction(area.Reaction.Name, params, token, h.cfg.OAuth.Trello.APIBase, h.cfg.OAuth.Trello.ClientID)
	case "gitlab":
		return connectors.ExecuteGitLabReaction(area.Reaction.Name, params, token, h.cfg.OAuth.GitLab.APIBase)
	case "todoist":
		return connectors.ExecuteTodoistReaction(area.Reaction.Name, params, token.AccessToken)
	default:
		return fmt.Errorf("reaction service not implemented: %s", area.Reaction.Service.Name)
	}
}

func (h *HookService) checkGitLabAction(area models.Area) {
    var hook models.Hook
    if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
        log.Printf("No hook found for area %s: %v", area.ID, err)
        return
    }
    params := make(map[string]interface{})
    if len(hook.Params) > 0 { _ = json.Unmarshal(hook.Params, &params) }
    token, err := h.oauthService.GetToken(area.UserID, "gitlab")
    if err != nil { log.Printf("No GitLab token for user %s: %v", area.UserID, err); return }
    triggered, err := connectors.ExecuteGitLabAction(area.Action.Name, params, token, h.cfg.OAuth.GitLab.APIBase, hook.LastChecked)
    if err != nil { log.Printf("GitLab action failed for area %s: %v", area.Name, err); return }
    now := time.Now(); hook.LastChecked = &now; database.DB.Save(&hook)
    if triggered { h.TriggerArea(area, "GitLab action triggered") }
}

func (h *HookService) checkTrelloAction(area models.Area) {
    var hook models.Hook
    if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
        log.Printf("No hook found for area %s: %v", area.ID, err)
        return
    }
    params := make(map[string]interface{})
    if len(hook.Params) > 0 { _ = json.Unmarshal(hook.Params, &params) }
    token, err := h.oauthService.GetToken(area.UserID, "trello")
    if err != nil {
        log.Printf("No Trello token for user %s: %v", area.UserID, err)
        return
    }
    triggered, err := connectors.ExecuteTrelloAction(area.Action.Name, params, token, h.cfg.OAuth.Trello.APIBase, h.cfg.OAuth.Trello.ClientID, hook.LastChecked)
    if err != nil {
        log.Printf("Trello action failed for area %s: %v", area.Name, err)
        return
    }
    if len(params) > 0 {
        if pjson, merr := json.Marshal(params); merr == nil {
            hook.Params = pjson
        }
    }
    now := time.Now()
    hook.LastChecked = &now
    database.DB.Save(&hook)
    if triggered { h.TriggerArea(area, "Trello action triggered") }
}

func (h *HookService) checkSheetsAction(area models.Area) {
	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
		log.Printf("No hook found for area %s: %v", area.ID, err)
		return
	}

	params := make(map[string]interface{})
	if len(hook.Params) > 0 {
		_ = json.Unmarshal(hook.Params, &params)
	}

	// Use GetTokenWithRefresh to auto-refresh expired Gmail tokens
	cfg, _ := config.Load()
	oauthCfg := &oauth2.Config{
		ClientID:     cfg.OAuth.Google.ClientID,
		ClientSecret: cfg.OAuth.Google.ClientSecret,
		RedirectURL:  cfg.OAuth.Google.RedirectURLOAuth,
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
	token, err := h.oauthService.GetTokenWithRefresh(area.UserID, "gmail", oauthCfg)
	if err != nil {
		log.Printf("No Google token for user %s: %v", area.UserID, err)
		return
	}

	triggered, err := connectors.ExecuteSheetsAction(area.Action.Name, params, token)
	if err != nil {
		log.Printf("Sheets action failed for area %s: %v", area.Name, err)
		return
	}
	if triggered {
		h.TriggerArea(area, "Sheets action triggered")
		now := time.Now()
		hook.LastChecked = &now
		database.DB.Save(&hook)
	}
}

func (h *HookService) checkDriveAction(area models.Area) {
	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
		log.Printf("No hook found for area %s: %v", area.ID, err)
		return
	}

	params := make(map[string]interface{})
	if len(hook.Params) > 0 {
		_ = json.Unmarshal(hook.Params, &params)
	}

	// Use GetTokenWithRefresh to auto-refresh expired Gmail tokens
	cfg, _ := config.Load()
	oauthCfg := &oauth2.Config{
		ClientID:     cfg.OAuth.Google.ClientID,
		ClientSecret: cfg.OAuth.Google.ClientSecret,
		RedirectURL:  cfg.OAuth.Google.RedirectURLOAuth,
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
	token, err := h.oauthService.GetTokenWithRefresh(area.UserID, "gmail", oauthCfg)
	if err != nil {
		log.Printf("No Google token for user %s: %v", area.UserID, err)
		return
	}

	triggered, err := connectors.ExecuteDriveAction(area.Action.Name, params, token)
	if err != nil {
		log.Printf("Drive action failed for area %s: %v", area.Name, err)
		return
	}
	if triggered {
		h.TriggerArea(area, "Drive action triggered")
		now := time.Now()
		hook.LastChecked = &now
		database.DB.Save(&hook)
	}
}

func (h *HookService) checkTasksAction(area models.Area) {
	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
		log.Printf("No hook found for area %s: %v", area.ID, err)
		return
	}

	params := make(map[string]interface{})
	if len(hook.Params) > 0 {
		_ = json.Unmarshal(hook.Params, &params)
	}

	// Use GetTokenWithRefresh to auto-refresh expired Gmail tokens
	cfg, _ := config.Load()
	oauthCfg := &oauth2.Config{
		ClientID:     cfg.OAuth.Google.ClientID,
		ClientSecret: cfg.OAuth.Google.ClientSecret,
		RedirectURL:  cfg.OAuth.Google.RedirectURLOAuth,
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
	token, err := h.oauthService.GetTokenWithRefresh(area.UserID, "gmail", oauthCfg)
	if err != nil {
		log.Printf("No Google token for user %s: %v", area.UserID, err)
		return
	}

	triggered, err := connectors.ExecuteTasksAction(area.Action.Name, params, token)
	if err != nil {
		log.Printf("Tasks action failed for area %s: %v", area.Name, err)
		return
	}
	if triggered {
		h.TriggerArea(area, "Tasks action triggered")
		now := time.Now()
		hook.LastChecked = &now
		database.DB.Save(&hook)
	}
}

func (h *HookService) checkSpotifyAction(area models.Area) {
	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
		log.Printf("No hook found for area %s: %v", area.ID, err)
		return
	}

	params := make(map[string]interface{})
	if len(hook.Params) > 0 {
		_ = json.Unmarshal(hook.Params, &params)
	}

	token, err := h.oauthService.GetToken(area.UserID, "spotify")
	if err != nil {
		log.Printf("No Spotify token for user %s: %v", area.UserID, err)
		return
	}

    result, err := connectors.ExecuteSpotifyAction(area.Action.Name, params, token)
    if err != nil {
        log.Printf("Spotify action failed for area %s: %v", area.Name, err)
        return
    }

    triggered := false

    switch area.Action.Name {
    case "playback_paused":
        if b, ok := result.(bool); ok && b {
            triggered = true
        }
    case "playlist_updated":
        if m, ok := result.(map[string]interface{}); ok {
            if b, ok2 := m["triggered"].(bool); ok2 {
                triggered = b
            }
            if nc, ok2 := m["new_count"].(int); ok2 {
                params["last_track_count"] = nc
            } else if f, ok2 := m["new_count"].(float64); ok2 {
                params["last_track_count"] = int(f)
            }
        }
    case "track_started", "track_liked":
        if track, ok := result.(*connectors.SpotifyTrack); ok && track != nil {
            triggered = true
            if track.ID != "" {
                params["last_track_id"] = track.ID
            }
        }
    default:
        if result != nil {
            if b, ok := result.(bool); ok {
                triggered = b
            } else {
                triggered = true
            }
        }
    }

    if len(params) > 0 {
        if pjson, merr := json.Marshal(params); merr == nil {
            hook.Params = pjson
        }
    }

    now := time.Now()
    hook.LastChecked = &now
    database.DB.Save(&hook)

    if triggered {
        h.TriggerArea(area, "Spotify action triggered")
    }
}

func (h *HookService) checkOutlookAction(area models.Area) {
	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
		log.Printf("No hook found for area %s: %v", area.ID, err)
		return
	}

	params := make(map[string]interface{})
	if len(hook.Params) > 0 {
		_ = json.Unmarshal(hook.Params, &params)
	}
	cfg, _ := config.Load()
	oauthCfg := &oauth2.Config{
		ClientID:     cfg.OAuth.Microsoft.ClientID,
		ClientSecret: cfg.OAuth.Microsoft.ClientSecret,
		RedirectURL:  cfg.OAuth.Microsoft.RedirectURL,
		Scopes: []string{
			"offline_access",
			"https://graph.microsoft.com/User.Read",
			"https://graph.microsoft.com/Mail.Read",
			"https://graph.microsoft.com/Mail.Send",
			"https://graph.microsoft.com/Calendars.Read",
			"https://graph.microsoft.com/Calendars.ReadWrite",
		},
		Endpoint: msazure.AzureADEndpoint(cfg.OAuth.Microsoft.Tenant),
	}
	token, err := h.oauthService.GetTokenWithRefresh(area.UserID, "outlook", oauthCfg)
	if err != nil {
		log.Printf("No Outlook token for user %s: %v", area.UserID, err)
		return
	}

	triggered, err := connectors.ExecuteOutlookAction(area.Action.Name, params, token, hook.LastChecked)
	if err != nil {
		log.Printf("Outlook action failed for area %s: %v", area.Name, err)
		return
	}
	if triggered {
		h.TriggerArea(area, "Outlook action triggered")
		now := time.Now()
		hook.LastChecked = &now
		database.DB.Save(&hook)
	}
}

func (h *HookService) checkDropboxAction(area models.Area) {
    var hook models.Hook
    if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
        log.Printf("No hook found for area %s: %v", area.ID, err)
        return
    }

    params := make(map[string]interface{})
    if len(hook.Params) > 0 {
        _ = json.Unmarshal(hook.Params, &params)
    }

    token, err := h.oauthService.GetToken(area.UserID, "dropbox")
    if err != nil {
        log.Printf("No Dropbox token for user %s: %v", area.UserID, err)
        return
    }

    if hook.LastChecked != nil {
        params["last_check"] = *hook.LastChecked
    }

    triggered, err := connectors.ExecuteDropboxAction(area.Action.Name, params, token)
    if err != nil {
        log.Printf("Dropbox action failed for area %s: %v", area.Name, err)
        return
    }

    now := time.Now()
    hook.LastChecked = &now
    database.DB.Save(&hook)

    if triggered {
        h.TriggerArea(area, "Dropbox action triggered")
    }
}

func (h *HookService) checkDribbbleAction(area models.Area) {
    var hook models.Hook
    if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
        log.Printf("No hook found for area %s: %v", area.ID, err)
        return
    }

    params := make(map[string]interface{})
    if len(hook.Params) > 0 {
        _ = json.Unmarshal(hook.Params, &params)
    }

    // Load state for stateful actions (like new_follower)
    state := make(map[string]interface{})
    if len(hook.State) > 0 {
        _ = json.Unmarshal(hook.State, &state)
    }

    // Add state to params for action execution
    if followerCount, ok := state["follower_count"].(float64); ok {
        params["last_follower_count"] = followerCount
    }

    token, err := h.oauthService.GetToken(area.UserID, "dribbble")
    if err != nil {
        log.Printf("No Dribbble token for user %s: %v", area.UserID, err)
        return
    }

    if hook.LastChecked != nil {
        params["last_check"] = hook.LastChecked.Format(time.RFC3339)
    }

    triggered, actionData, err := connectors.ExecuteDribbbleAction(area.Action.Name, params, area.UserID.String(), token.AccessToken)
    if err != nil {
        log.Printf("Dribbble action failed for area %s: %v", area.Name, err)
        return
    }

    // Update state with new data from action
    if actionData != nil {
        if followerCount, ok := actionData["follower_count"].(int); ok {
            state["follower_count"] = followerCount
        } else if followerCount, ok := actionData["follower_count"].(float64); ok {
            state["follower_count"] = followerCount
        }
    }

    // Save updated state
    stateBytes, _ := json.Marshal(state)
    hook.State = stateBytes

    now := time.Now()
    hook.LastChecked = &now
    database.DB.Save(&hook)

    if triggered {
        message := fmt.Sprintf("Dribbble action triggered: %s", area.Action.Name)
        if actionData != nil {
            if title, ok := actionData["title"].(string); ok {
                message = fmt.Sprintf("Dribbble: %s", title)
            } else if newFollowers, ok := actionData["new_followers"].(int); ok {
                message = fmt.Sprintf("Dribbble: +%d new follower(s)", newFollowers)
            }
        }
        h.TriggerArea(area, message)
    }
}

func (h *HookService) checkXAction(area models.Area) {
    var hook models.Hook
    if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
        log.Printf("No hook found for area %s: %v", area.ID, err)
        return
    }

    params := make(map[string]interface{})
    if len(hook.Params) > 0 {
        _ = json.Unmarshal(hook.Params, &params)
    }

    token, err := h.oauthService.GetToken(area.UserID, "x")
    if err != nil {
        log.Printf("No X token for user %s: %v", area.UserID, err)
        return
    }

    triggered, err := connectors.ExecuteXAction(area.Action.Name, params, token, h.cfg.OAuth.X.APIBase, hook.LastChecked)
    if err != nil {
        log.Printf("X action failed for area %s: %v", area.Name, err)
        return
    }
    now := time.Now()
    hook.LastChecked = &now
    database.DB.Save(&hook)
    if triggered {
        h.TriggerArea(area, "X action triggered")
    }
}

func (h *HookService) checkNotionAction(area models.Area) {
    var hook models.Hook
    if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
        log.Printf("No hook found for area %s: %v", area.ID, err)
        return
    }
    params := make(map[string]interface{})
    if len(hook.Params) > 0 {
        _ = json.Unmarshal(hook.Params, &params)
    }
    token, err := h.oauthService.GetToken(area.UserID, "notion")
    if err != nil {
        log.Printf("No Notion token for user %s: %v", area.UserID, err)
        return
    }
    triggered, err := connectors.ExecuteNotionAction(area.Action.Name, params, token, h.cfg.OAuth.Notion.APIBase, h.cfg.OAuth.Notion.Version, hook.LastChecked)
    if err != nil {
        log.Printf("Notion action failed for area %s: %v", area.Name, err)
        return
    }
    now := time.Now()
    hook.LastChecked = &now
    database.DB.Save(&hook)
    if triggered {
        h.TriggerArea(area, "Notion action triggered")
    }
}

func (h *HookService) checkLinkedInAction(area models.Area) {
	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
		log.Printf("No hook found for area %s: %v", area.ID, err)
		return
	}

	params := make(map[string]interface{})
	if len(hook.Params) > 0 {
		_ = json.Unmarshal(hook.Params, &params)
	}

	// Add last_check to params if available
	if hook.LastChecked != nil {
		params["last_check"] = *hook.LastChecked
	}

	token, err := h.oauthService.GetToken(area.UserID, "linkedin")
	if err != nil {
		log.Printf("[LinkedIn] No token for user %s: %v", area.UserID, err)
		return
	}

	triggered, err := connectors.ExecuteLinkedInAction(area.Action.Name, params, area.UserID.String(), token.AccessToken)
	if err != nil {
		log.Printf("[LinkedIn] Action failed for area %s: %v", area.Name, err)
		return
	}

	now := time.Now()
	hook.LastChecked = &now
	database.DB.Save(&hook)

	if triggered {
		log.Printf("[LinkedIn] Action triggered for area %s", area.Name)
		h.TriggerArea(area, "LinkedIn action triggered")
	}
}

func (h *HookService) checkTwitchAction(area models.Area) {
    var hook models.Hook
    if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
        log.Printf("No hook found for area %s: %v", area.ID, err)
        return
    }

    params := make(map[string]interface{})
    if len(hook.Params) > 0 {
        _ = json.Unmarshal(hook.Params, &params)
    }

    // Add stored state from previous check
    if hook.State != nil && len(hook.State) > 0 {
        var state map[string]interface{}
        if err := json.Unmarshal(hook.State, &state); err == nil {
            for k, v := range state {
                params[k] = v
            }
        }
    }

    token, err := h.oauthService.GetToken(area.UserID, "twitch")
    if err != nil {
        log.Printf("No Twitch token for user %s: %v", area.UserID, err)
        return
    }

    triggered, newState, err := connectors.ExecuteTwitchAction(
        area.Action.Name,
        params,
        area.UserID.String(),
        token.AccessToken,
        h.cfg.OAuth.Twitch.ClientID,
    )

    if err != nil {
        log.Printf("Twitch action failed for area %s: %v", area.Name, err)
        return
    }

    // Save new state
    if newState != nil {
        stateJSON, _ := json.Marshal(newState)
        hook.State = stateJSON
    }

    now := time.Now()
    hook.LastChecked = &now
    database.DB.Save(&hook)

    if triggered {
        h.TriggerArea(area, "Twitch action triggered")
    }
}

func (h *HookService) checkRedditAction(area models.Area) {
    fmt.Printf("[Reddit] Checking action %s for area %s\n", area.Action.Name, area.Name)

    var hook models.Hook
    if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
        fmt.Printf("[Reddit] Error finding hook: %v\n", err)
        return
    }

    token, err := h.oauthService.GetToken(area.UserID, "reddit")
    if err != nil {
        fmt.Printf("[Reddit] Error getting token: %v\n", err)
        return
    }

    var params map[string]interface{}
    if area.Action.Parameters != nil {
        if err := json.Unmarshal(area.Action.Parameters, &params); err != nil {
            fmt.Printf("[Reddit] Error parsing action parameters: %v\n", err)
            params = make(map[string]interface{})
        }
    } else {
        params = make(map[string]interface{})
    }

    // Ajouter last_check pour éviter les doublons
    if hook.LastChecked != nil {
        params["last_check"] = float64(hook.LastChecked.Unix())
    } else {
        params["last_check"] = float64(time.Now().Add(-30 * time.Second).Unix())
    }

    triggered, err := connectors.ExecuteRedditAction(area.Action.Name, params, area.UserID.String(), token.AccessToken)
    if err != nil {
        fmt.Printf("[Reddit] Error executing action: %v\n", err)
        return
    }

    now := time.Now()
    hook.LastChecked = &now
    database.DB.Save(&hook)

    if triggered {
        h.TriggerArea(area, "Reddit action triggered")
    }
}

func (h *HookService) checkTodoistAction(area models.Area) {
    var hook models.Hook
    if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
        log.Printf("No hook found for area %s: %v", area.ID, err)
        return
    }

    params := make(map[string]interface{})
    if len(hook.Params) > 0 {
        _ = json.Unmarshal(hook.Params, &params)
    }

    token, err := h.oauthService.GetToken(area.UserID, "todoist")
    if err != nil {
        log.Printf("No Todoist token for user %s: %v", area.UserID, err)
        return
    }

    triggered, err := connectors.ExecuteTodoistAction(area.Action.Name, params, token.AccessToken, hook.LastChecked)
    if err != nil {
        log.Printf("Todoist action failed for area %s: %v", area.Name, err)
        return
    }

    if len(params) > 0 {
        if pjson, merr := json.Marshal(params); merr == nil {
            hook.Params = pjson
        }
    }

    now := time.Now()
    hook.LastChecked = &now
    database.DB.Save(&hook)

    if triggered {
        h.TriggerArea(area, "Todoist action triggered")
    }
}

func (h *HookService) executeGoogleReaction(area models.Area) error {
	switch area.Reaction.Name {
	case "send_email":
		log.Printf("Sending email via Google (simulated)")
		return nil
	case "save_to_drive":
		log.Printf("Saving file to Google Drive (simulated)")
		return nil
	default:
		return fmt.Errorf("unknown Google reaction: %s", area.Reaction.Name)
	}
}

func (h *HookService) executeFacebookReaction(area models.Area) error {
	switch area.Reaction.Name {
	case "like_message":
		log.Printf("Liking message on Facebook (simulated)")
		return nil
	case "post_message":
		log.Printf("Posting message on Facebook (simulated)")
		return nil
	default:
		return fmt.Errorf("unknown Facebook reaction: %s", area.Reaction.Name)
	}
}

func (h *HookService) executeTwitterReaction(area models.Area) error {
	switch area.Reaction.Name {
	case "tweet":
		log.Printf("Posting tweet (simulated)")
		return nil
	case "follow_user":
		log.Printf("Following user on Twitter (simulated)")
		return nil
	default:
		return fmt.Errorf("unknown Twitter reaction: %s", area.Reaction.Name)
	}
}

func (h *HookService) executeGitHubReaction(area models.Area) error {
	switch area.Reaction.Name {
	case "create_issue":
		log.Printf("Creating GitHub issue (simulated)")
		return nil
	case "comment_on_issue":
		log.Printf("Commenting on GitHub issue (simulated)")
		return nil
	default:
		return fmt.Errorf("unknown GitHub reaction: %s", area.Reaction.Name)
	}
}

func (h *HookService) executeTimerReaction(area models.Area) error {
	params := map[string]interface{}{
		"message": "Timer triggered: " + area.Name,
		"event":   "Area execution: " + area.ID.String(),
	}

	return connectors.ExecuteTimerReaction(area.Reaction.Name, params)
}
