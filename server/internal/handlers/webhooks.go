package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"area-server/internal/database"
	"area-server/internal/models"
	"area-server/internal/services"
	"area-server/pkg/auth"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type WebhookHandler struct {
	jwtManager  *auth.JWTManager
	hookService *services.HookService
}

func NewWebhookHandler(jwtManager *auth.JWTManager, hookService *services.HookService) *WebhookHandler {
	return &WebhookHandler{
		jwtManager:  jwtManager,
		hookService: hookService,
	}
}

type WebhookPayload struct {
	Service   string                 `json:"service"`
	Event     string                 `json:"event"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

type GitHubWebhookPayload struct {
	Action string `json:"action"`
	Issue  struct {
		ID     int    `json:"id"`
		Title  string `json:"title"`
		Body   string `json:"body"`
		State  string `json:"state"`
		User   struct {
			Login string `json:"login"`
		} `json:"user"`
	} `json:"issue"`
	Repository struct {
		Name string `json:"name"`
		FullName string `json:"full_name"`
	} `json:"repository"`
}

type GoogleWebhookPayload struct {
	Message struct {
		Data string `json:"data"`
	} `json:"message"`
	Subscription string `json:"subscription"`
}

type FacebookWebhookPayload struct {
	Object string `json:"object"`
	Entry  []struct {
		ID        string `json:"id"`
		Time      int64  `json:"time"`
		Messaging []struct {
			Sender struct {
				ID string `json:"id"`
			} `json:"sender"`
			Recipient struct {
				ID string `json:"id"`
			} `json:"recipient"`
			Message struct {
				Text string `json:"text"`
			} `json:"message"`
		} `json:"messaging"`
	} `json:"entry"`
}

func (h *WebhookHandler) ReceiveWebhook(c *gin.Context) {
	serviceName := c.Param("service")
	
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON payload"})
		return
	}

	fmt.Printf("Webhook received from %s: %+v\n", serviceName, payload)

	switch serviceName {
	case "github":
		h.processGitHubWebhook(c, payload)
	case "google":
		h.processGoogleWebhook(c, payload)
	case "facebook":
		h.processFacebookWebhook(c, payload)
	case "outlook":
		h.processOutlookWebhook(c, payload)
	case "gmail":
		h.processGmailWebhook(c, payload)
	default:
		h.processGenericWebhook(c, serviceName, payload)
	}

	c.JSON(http.StatusOK, gin.H{"status": "webhook processed"})
}

func (h *WebhookHandler) processGitHubWebhook(c *gin.Context, payload map[string]interface{}) {
	jsonData, _ := json.Marshal(payload)
	var githubPayload GitHubWebhookPayload
	json.Unmarshal(jsonData, &githubPayload)

	var areas []models.Area
	database.DB.Where("action_id IN (SELECT id FROM actions WHERE service_id IN (SELECT id FROM services WHERE name = ?) AND name = ?)", "github", "new_issue").
		Preload("Action").
		Preload("Reaction").
		Preload("User").
		Find(&areas)

    for _, area := range areas {
        if area.IsActive {
            database.DB.Preload("Action.Service").Preload("Reaction.Service").First(&area)
            h.hookService.TriggerArea(area, fmt.Sprintf("GitHub issue created: %s", githubPayload.Issue.Title))
        }
    }
}

func (h *WebhookHandler) processGoogleWebhook(c *gin.Context, payload map[string]interface{}) {
	jsonData, _ := json.Marshal(payload)
	var googlePayload GoogleWebhookPayload
	json.Unmarshal(jsonData, &googlePayload)

	var areas []models.Area
	database.DB.Where("action_id IN (SELECT id FROM actions WHERE service_id IN (SELECT id FROM services WHERE name = ?) AND name = ?)", "google", "new_email").
		Preload("Action").
		Preload("Reaction").
		Preload("User").
		Find(&areas)

    for _, area := range areas {
        if area.IsActive {
            database.DB.Preload("Action.Service").Preload("Reaction.Service").First(&area)
            h.hookService.TriggerArea(area, "New email received via webhook")
        }
    }
}

func (h *WebhookHandler) processFacebookWebhook(c *gin.Context, payload map[string]interface{}) {
	jsonData, _ := json.Marshal(payload)
	var facebookPayload FacebookWebhookPayload
	json.Unmarshal(jsonData, &facebookPayload)

	var areas []models.Area
	database.DB.Where("action_id IN (SELECT id FROM actions WHERE service_id IN (SELECT id FROM services WHERE name = ?) AND name = ?)", "facebook", "new_message_inbox").
		Preload("Action").
		Preload("Reaction").
		Preload("User").
		Find(&areas)

    for _, area := range areas {
        if area.IsActive {
            database.DB.Preload("Action.Service").Preload("Reaction.Service").First(&area)
            h.hookService.TriggerArea(area, "New Facebook message received via webhook")
        }
    }
}

func (h *WebhookHandler) processOutlookWebhook(c *gin.Context, payload map[string]interface{}) {
	var areas []models.Area
	database.DB.Where("action_id IN (SELECT id FROM actions WHERE service_id IN (SELECT id FROM services WHERE name = ?) AND name = ?)", "outlook", "email_from_user").
		Preload("Action").
		Preload("Reaction").
		Preload("User").
		Find(&areas)

    for _, area := range areas {
        if area.IsActive {
            database.DB.Preload("Action.Service").Preload("Reaction.Service").First(&area)
            h.hookService.TriggerArea(area, "New Outlook email received via webhook")
        }
    }
}

func (h *WebhookHandler) processGmailWebhook(c *gin.Context, payload map[string]interface{}) {
	var areas []models.Area
	database.DB.Where("action_id IN (SELECT id FROM actions WHERE service_id IN (SELECT id FROM services WHERE name = ?) AND name = ?)", "gmail", "new_gmail_message").
		Preload("Action").
		Preload("Reaction").
		Preload("User").
		Find(&areas)

    for _, area := range areas {
        if area.IsActive {
            database.DB.Preload("Action.Service").Preload("Reaction.Service").First(&area)
            h.hookService.TriggerArea(area, "New Gmail message received via webhook")
        }
    }
}

func (h *WebhookHandler) processGenericWebhook(c *gin.Context, serviceName string, payload map[string]interface{}) {
	var areas []models.Area
	database.DB.Where("action_id IN (SELECT id FROM actions WHERE service_id IN (SELECT id FROM services WHERE name = ?))", serviceName).
		Preload("Action").
		Preload("Reaction").
		Preload("User").
		Find(&areas)

	for _, area := range areas {
		if area.IsActive {
			execution := models.AreaExecution{
				ID:         uuid.New(),
				AreaID:     area.ID,
				Status:     "success",
				Message:    fmt.Sprintf("Webhook received from %s", serviceName),
				ExecutedAt: time.Now(),
				CreatedAt:  time.Now(),
			}

			database.DB.Create(&execution)

			area.TriggerCount++
			now := time.Now()
			area.LastTriggered = &now
			database.DB.Save(&area)
		}
	}
}

func (h *WebhookHandler) GetWebhookLogs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Webhook logs endpoint - to be implemented with proper logging",
		"logs":    []string{},
	})
}

func (h *WebhookHandler) TestWebhook(c *gin.Context) {
	serviceName := c.Param("service")
	
	testPayload := map[string]interface{}{
		"test":      true,
		"service":   serviceName,
		"timestamp": time.Now(),
		"message":   "Test webhook payload",
	}

	h.processGenericWebhook(c, serviceName, testPayload)

	c.JSON(http.StatusOK, gin.H{
		"message": "Test webhook processed successfully",
		"payload": testPayload,
	})
}
