package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"area-server/internal/database"
	"area-server/internal/models"
	"area-server/internal/services"
	"area-server/internal/config"
	"area-server/pkg/auth"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type AreaHandler struct {
	jwtManager  *auth.JWTManager
	hookService *services.HookService
}

func NewAreaHandler(jwtManager *auth.JWTManager, hookService *services.HookService) *AreaHandler {
	return &AreaHandler{
		jwtManager:  jwtManager,
		hookService: hookService,
	}
}

type CreateAreaRequest struct {
	ActionID       string                 `json:"action_id" binding:"required"`
	ReactionID     string                 `json:"reaction_id" binding:"required"`
	Name           string                 `json:"name" binding:"required"`
	Description    string                 `json:"description"`
	ActionParams   map[string]interface{} `json:"action_params"`
	ReactionParams map[string]interface{} `json:"reaction_params"`
}

type UpdateAreaRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsActive    *bool  `json:"is_active"`
}

func (h *AreaHandler) CreateArea(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var req CreateAreaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var action models.Action
	if err := database.DB.Where("id = ? AND is_active = ?", req.ActionID, true).First(&action).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid action"})
		return
	}

	var reaction models.Reaction
	if err := database.DB.Where("id = ? AND is_active = ?", req.ReactionID, true).First(&reaction).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reaction"})
		return
	}

	var actionService models.Service
	if err := database.DB.Where("id = ?", action.ServiceID).First(&actionService).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Action service not found"})
		return
	}

	var reactionService models.Service
	if err := database.DB.Where("id = ?", reaction.ServiceID).First(&reactionService).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Reaction service not found"})
		return
	}

		if actionService.Name == "google" || actionService.Name == "gmail" || actionService.Name == "google_calendar" ||
			actionService.Name == "google_drive" || actionService.Name == "google_sheets" ||
			actionService.Name == "google_tasks" || actionService.Name == "discord" || actionService.Name == "outlook" ||
		actionService.Name == "github" || actionService.Name == "spotify" || actionService.Name == "dropbox" ||
		actionService.Name == "x" || actionService.Name == "notion" || actionService.Name == "linkedin" || actionService.Name == "twitch" ||
    actionService.Name == "trello" || actionService.Name == "gitlab" || actionService.Name == "todoist" || actionService.Name == "dribbble" || actionService.Name == "reddit" {
        var oauthToken models.OAuthToken
        serviceNames := []string{"gmail"}
        if actionService.Name == "discord" {
            serviceNames = []string{"discord"}
		} else if actionService.Name == "outlook" {
			serviceNames = []string{"outlook"}
		} else if actionService.Name == "spotify" {
			serviceNames = []string{"spotify"}
        } else if actionService.Name == "github" {
			serviceNames = []string{"github"}
        } else if actionService.Name == "dropbox" {
            serviceNames = []string{"dropbox"}
        } else if actionService.Name == "x" {
            serviceNames = []string{"x"}
        } else if actionService.Name == "notion" {
            serviceNames = []string{"notion"}
        } else if actionService.Name == "dribbble" {
            serviceNames = []string{"dribbble"}
        } else if actionService.Name == "trello" {
            serviceNames = []string{"trello"}
        } else if actionService.Name == "gitlab" {
            serviceNames = []string{"gitlab"}
        } else if actionService.Name == "linkedin" {
            serviceNames = []string{"linkedin"}
        } else if actionService.Name == "todoist" {
            serviceNames = []string{"todoist"}
        } else if actionService.Name == "reddit" {
            serviceNames = []string{"reddit"}
        } else if actionService.Name == "twitch" {
            serviceNames = []string{"twitch"}
        } else if actionService.Name == "dribbble" {
            serviceNames = []string{"dribbble"}
        }
        if err := database.DB.Where("user_id = ? AND service_name IN ? AND is_active = ?", userID, serviceNames, true).First(&oauthToken).Error; err != nil {
            c.JSON(http.StatusForbidden, gin.H{"error": fmt.Sprintf("Please connect your %s account first", actionService.Name)})
            return
        }
    } else if actionService.Name == "timer" || actionService.Name == "weather" {
    } else {
		var userService models.UserService
		if err := database.DB.Where("user_id = ? AND service_id = ? AND is_active = ?", userID, action.ServiceID, true).First(&userService).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "User not subscribed to action service"})
			return
		}
	}

    if reactionService.Name == "google" || reactionService.Name == "gmail" || reactionService.Name == "google_calendar" || 
        reactionService.Name == "google_drive" || reactionService.Name == "google_sheets" || 
        reactionService.Name == "google_tasks" || reactionService.Name == "discord" || reactionService.Name == "outlook" || 
        reactionService.Name == "spotify" || reactionService.Name == "github" || reactionService.Name == "dropbox" || reactionService.Name == "x" || 
        reactionService.Name == "notion" || reactionService.Name == "linkedin" || reactionService.Name == "trello" || reactionService.Name == "gitlab" ||
        reactionService.Name == "todoist" || reactionService.Name == "reddit" || reactionService.Name == "twitch" || reactionService.Name == "dribbble" {
        var oauthToken models.OAuthToken
        serviceNames := []string{"gmail"}
        if reactionService.Name == "discord" {
            serviceNames = []string{"discord"}
		} else if reactionService.Name == "outlook" {
			serviceNames = []string{"outlook"}
		} else if reactionService.Name == "spotify" {
			serviceNames = []string{"spotify"}
        } else if reactionService.Name == "github" {
            serviceNames = []string{"github"}
        } else if reactionService.Name == "dropbox" {
            serviceNames = []string{"dropbox"}
        } else if reactionService.Name == "x" {
            serviceNames = []string{"x"}
        } else if reactionService.Name == "notion" {
            serviceNames = []string{"notion"}
        } else if reactionService.Name == "trello" {
            serviceNames = []string{"trello"}
        } else if reactionService.Name == "gitlab" {
            serviceNames = []string{"gitlab"}
        } else if reactionService.Name == "linkedin" {
            serviceNames = []string{"linkedin"}
        } else if reactionService.Name == "todoist" {
            serviceNames = []string{"todoist"}
        } else if reactionService.Name == "reddit" {
            serviceNames = []string{"reddit"}
        } else if reactionService.Name == "twitch" {
            serviceNames = []string{"twitch"}
        } else if reactionService.Name == "instagram" {
            serviceNames = []string{"instagram"}
        } else if reactionService.Name == "dribbble" {
            serviceNames = []string{"dribbble"}
        }
        if err := database.DB.Where("user_id = ? AND service_name IN ? AND is_active = ?", userID, serviceNames, true).First(&oauthToken).Error; err != nil {
            c.JSON(http.StatusForbidden, gin.H{"error": fmt.Sprintf("Please connect your %s account first", reactionService.Name)})
            return
        }
    } else if reactionService.Name == "timer" || reactionService.Name == "weather" {
    } else {
		var userService models.UserService
		if err := database.DB.Where("user_id = ? AND service_id = ? AND is_active = ?", userID, reaction.ServiceID, true).First(&userService).Error; err != nil {
			c.JSON(http.StatusForbidden, gin.H{"error": "User not subscribed to reaction service"})
			return
		}
	}

	area := models.Area{
		ID:          uuid.New(),
		UserID:      userID.(uuid.UUID),
		ActionID:    uuid.MustParse(req.ActionID),
		ReactionID:  uuid.MustParse(req.ReactionID),
		Name:        req.Name,
		Description: req.Description,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := database.DB.Create(&area).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create area"})
		return
	}

	var (
		paramsJSON         []byte
		reactionParamsJSON []byte
		err                error
	)

	if req.ActionParams != nil {
		paramsJSON, err = json.Marshal(req.ActionParams)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid action parameters"})
			return
		}
	} else {
		paramsJSON = []byte("{}")
	}

	if req.ReactionParams != nil {
		reactionParamsJSON, err = json.Marshal(req.ReactionParams)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reaction parameters"})
			return
		}
	} else {
		reactionParamsJSON = []byte("{}")
	}

	hook := models.Hook{
		ID:             uuid.New(),
		AreaID:         area.ID,
		Type:           "polling",
		Params:         paramsJSON,
		ReactionParams: reactionParamsJSON,
		CreatedAt:      time.Now(),
		UpdatedAt:      time.Now(),
	}

	var act models.Action
	database.DB.Where("id = ?", area.ActionID).Preload("Service").First(&act)

	if act.Service.Name == "timer" {
		hook.NextCheck = time.Now().Add(1 * time.Minute)
	} else {
		cfg, _ := config.Load()
		interval := time.Duration(cfg.Hooks.PollingIntervalSeconds) * time.Second
		if interval <= 0 { interval = 30 * time.Second }
		hook.NextCheck = time.Now().Add(interval)
	}

	if err := database.DB.Create(&hook).Error; err != nil {
		log.Printf("Failed to create hook: %v", err)
	}

	database.DB.Preload("Action").Preload("Reaction").Preload("Action.Service").Preload("Reaction.Service").First(&area)

	c.JSON(http.StatusCreated, area)
}

func (h *AreaHandler) GetAreas(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	// Check if filtering by favorites
	favoriteFilter := c.Query("favorite")

	query := database.DB.Where("user_id = ?", userID)
	if favoriteFilter == "true" {
		query = query.Where("is_favorite = ?", true)
	}

	var areas []models.Area
	if err := query.Preload("Action").Preload("Reaction").Preload("Action.Service").Preload("Reaction.Service").Find(&areas).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch areas"})
		return
	}

	c.JSON(http.StatusOK, areas)
}

func (h *AreaHandler) GetArea(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	areaID := c.Param("id")

	var area models.Area
	if err := database.DB.Where("id = ? AND user_id = ?", areaID, userID).Preload("Action").Preload("Reaction").Preload("Action.Service").Preload("Reaction.Service").First(&area).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Area not found"})
		return
	}

	c.JSON(http.StatusOK, area)
}

func (h *AreaHandler) UpdateArea(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	areaID := c.Param("id")

	var area models.Area
	if err := database.DB.Where("id = ? AND user_id = ?", areaID, userID).First(&area).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Area not found"})
		return
	}

	var req UpdateAreaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Name != "" {
		area.Name = req.Name
	}
	if req.Description != "" {
		area.Description = req.Description
	}
	if req.IsActive != nil {
		area.IsActive = *req.IsActive
	}
	area.UpdatedAt = time.Now()

	if err := database.DB.Save(&area).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update area"})
		return
	}

	database.DB.Preload("Action").Preload("Reaction").Preload("Action.Service").Preload("Reaction.Service").First(&area)

	c.JSON(http.StatusOK, area)
}

func (h *AreaHandler) DeleteArea(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	areaID := c.Param("id")

	var area models.Area
	if err := database.DB.Where("id = ? AND user_id = ?", areaID, userID).First(&area).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Area not found"})
		return
	}

	if err := database.DB.Where("area_id = ?", areaID).Delete(&models.Hook{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete area hooks"})
		return
	}

	if err := database.DB.Where("area_id = ?", areaID).Delete(&models.AreaExecution{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete area executions"})
		return
	}

	if err := database.DB.Delete(&area).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete area"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Area deleted successfully"})
}
func (h *AreaHandler) GetAreaExecutions(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	areaID := c.Param("id")

	var area models.Area
	if err := database.DB.Where("id = ? AND user_id = ?", areaID, userID).First(&area).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Area not found"})
		return
	}

	var executions []models.AreaExecution
	if err := database.DB.Where("area_id = ?", areaID).Order("created_at DESC").Limit(100).Find(&executions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch executions"})
		return
	}

	c.JSON(http.StatusOK, executions)
}

func (h *AreaHandler) TriggerArea(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	areaID := c.Param("id")

	var area models.Area
	if err := database.DB.Where("id = ? AND user_id = ?", areaID, userID).Preload("Action").Preload("Reaction").Preload("Reaction.Service").First(&area).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Area not found"})
		return
	}

	h.hookService.TriggerArea(area, "Manually triggered")

	c.JSON(http.StatusOK, gin.H{"message": "Area triggered successfully"})
}

func (h *AreaHandler) ToggleFavorite(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	areaID := c.Param("id")

	var area models.Area
	if err := database.DB.Where("id = ? AND user_id = ?", areaID, userID).First(&area).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Area not found"})
		return
	}

	area.IsFavorite = !area.IsFavorite
	if err := database.DB.Save(&area).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update favorite status"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Favorite status updated successfully",
		"is_favorite": area.IsFavorite,
	})
}

func (h *AreaHandler) GetAreaParams(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	areaID := c.Param("id")

	var area models.Area
	if err := database.DB.Where("id = ? AND user_id = ?", areaID, userID).First(&area).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Area not found"})
		return
	}

	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{"action_params": gin.H{}, "reaction_params": gin.H{}})
		return
	}

	var actionParams map[string]interface{}
	var reactionParams map[string]interface{}

	if len(hook.Params) > 0 {
		_ = json.Unmarshal(hook.Params, &actionParams)
	}
	if len(hook.ReactionParams) > 0 {
		_ = json.Unmarshal(hook.ReactionParams, &reactionParams)
	}

	if actionParams == nil { actionParams = map[string]interface{}{} }
	if reactionParams == nil { reactionParams = map[string]interface{}{} }

	c.JSON(http.StatusOK, gin.H{
		"action_params":   actionParams,
		"reaction_params": reactionParams,
	})
}

func (h *AreaHandler) UpdateAreaParams(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	areaID := c.Param("id")

	var area models.Area
	if err := database.DB.Where("id = ? AND user_id = ?", areaID, userID).
		Preload("Action").
		Preload("Reaction").
		Preload("Action.Service").
		Preload("Reaction.Service").
		First(&area).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Area not found"})
		return
	}

	var req struct {
		ActionParams   map[string]interface{} `json:"action_params"`
		ReactionParams map[string]interface{} `json:"reaction_params"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	aph := &AreaParamsHandler{}
	if req.ActionParams != nil {
		if err := aph.validateParameters(area.Action, req.ActionParams); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}
	if req.ReactionParams != nil {
		if err := aph.validateReactionParameters(area.Reaction, req.ReactionParams); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	}

	var hook models.Hook
	if err := database.DB.Where("area_id = ?", area.ID).First(&hook).Error; err != nil {
		hook.AreaID = area.ID
		hook.Type = "polling"
		hook.IsActive = true
		hook.LastCheck = time.Now()
		hook.NextCheck = time.Now().Add(1 * time.Minute)
		hook.CreatedAt = time.Now()
	}

	if req.ActionParams != nil {
		if b, err := json.Marshal(req.ActionParams); err == nil {
			hook.Params = b
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid action_params JSON"})
			return
		}
	}
	if req.ReactionParams != nil {
		if b, err := json.Marshal(req.ReactionParams); err == nil {
			hook.ReactionParams = b
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid reaction_params JSON"})
			return
		}
	}

	hook.UpdatedAt = time.Now()
	hook.NextCheck = time.Now()

	if hook.ID == (uuid.UUID{}) {
		hook.ID = uuid.New()
		if err := database.DB.Create(&hook).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create hook for area"})
			return
		}
	} else {
		if err := database.DB.Save(&hook).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update area params"})
			return
		}
	}

	var actionParams map[string]interface{}
	var reactionParams map[string]interface{}
	_ = json.Unmarshal(hook.Params, &actionParams)
	_ = json.Unmarshal(hook.ReactionParams, &reactionParams)
	if actionParams == nil { actionParams = map[string]interface{}{} }
	if reactionParams == nil { reactionParams = map[string]interface{}{} }

	c.JSON(http.StatusOK, gin.H{
		"action_params":   actionParams,
		"reaction_params": reactionParams,
	})
}
