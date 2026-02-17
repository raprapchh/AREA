package handlers

import (
	"net/http"

	"area-server/internal/database"
	"area-server/internal/models"
	"area-server/pkg/auth"

	"github.com/gin-gonic/gin"
)

type ActionHandler struct {
	jwtManager *auth.JWTManager
}

func NewActionHandler(jwtManager *auth.JWTManager) *ActionHandler {
	return &ActionHandler{
		jwtManager: jwtManager,
	}
}

func (h *ActionHandler) GetActions(c *gin.Context) {
	var actions []models.Action
	if err := database.DB.Where("is_active = ?", true).Preload("Service").Find(&actions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch actions"})
		return
	}

	c.JSON(http.StatusOK, actions)
}

func (h *ActionHandler) GetAction(c *gin.Context) {
	actionID := c.Param("id")
	
	var action models.Action
	if err := database.DB.Where("id = ? AND is_active = ?", actionID, true).Preload("Service").First(&action).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Action not found"})
		return
	}

	c.JSON(http.StatusOK, action)
}

func (h *ActionHandler) GetActionsByService(c *gin.Context) {
	serviceID := c.Param("serviceId")
	
	var actions []models.Action
	if err := database.DB.Where("service_id = ? AND is_active = ?", serviceID, true).Preload("Service").Find(&actions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch actions"})
		return
	}

	c.JSON(http.StatusOK, actions)
}

func (h *ActionHandler) GetUserActions(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var userServices []models.UserService
	if err := database.DB.Where("user_id = ? AND is_active = ?", userID, true).Find(&userServices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user services"})
		return
	}

	if len(userServices) == 0 {
		c.JSON(http.StatusOK, []models.Action{})
		return
	}

	serviceIDs := make([]string, len(userServices))
	for i, us := range userServices {
		serviceIDs[i] = us.ServiceID.String()
	}

	var actions []models.Action
	if err := database.DB.Where("service_id IN ? AND is_active = ?", serviceIDs, true).Preload("Service").Find(&actions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch actions"})
		return
	}

	c.JSON(http.StatusOK, actions)
}
