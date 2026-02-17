package handlers

import (
	"net/http"
	"time"

	"area-server/internal/database"
	"area-server/internal/models"
	"area-server/pkg/auth"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type ServiceHandler struct {
	jwtManager *auth.JWTManager
}

func NewServiceHandler(jwtManager *auth.JWTManager) *ServiceHandler {
	return &ServiceHandler{
		jwtManager: jwtManager,
	}
}

func (h *ServiceHandler) GetServices(c *gin.Context) {
	var services []models.Service
	if err := database.DB.Where("is_active = ?", true).Find(&services).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch services"})
		return
	}

	c.JSON(http.StatusOK, services)
}

func (h *ServiceHandler) GetService(c *gin.Context) {
	serviceID := c.Param("id")
	
	var service models.Service
	if err := database.DB.Where("id = ? AND is_active = ?", serviceID, true).First(&service).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Service not found"})
		return
	}

	database.DB.Preload("Actions", "is_active = ?", true).Preload("Reactions", "is_active = ?", true).Find(&service)

	c.JSON(http.StatusOK, service)
}

func (h *ServiceHandler) GetUserServices(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var userServices []models.UserService
	if err := database.DB.Where("user_id = ?", userID).Preload("Service").Find(&userServices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch user services"})
		return
	}

	c.JSON(http.StatusOK, userServices)
}

func (h *ServiceHandler) SubscribeToService(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	serviceID := c.Param("id")
	
	var service models.Service
	if err := database.DB.Where("id = ? AND is_active = ?", serviceID, true).First(&service).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Service not found"})
		return
	}

    var existingSubscription models.UserService
    if err := database.DB.Where("user_id = ? AND service_id = ?", userID, serviceID).Preload("Service").First(&existingSubscription).Error; err == nil {
        c.JSON(http.StatusOK, gin.H{
            "message":      "already subscribed",
            "subscription": existingSubscription,
        })
        return
    }

	userService := models.UserService{
		ID:        uuid.New(),
		UserID:    userID.(uuid.UUID),
		ServiceID: uuid.MustParse(serviceID),
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := database.DB.Create(&userService).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to subscribe to service"})
		return
	}

    database.DB.Preload("Service").First(&userService)

    c.JSON(http.StatusCreated, gin.H{
        "message":      "subscribed",
        "subscription": userService,
    })
}

func (h *ServiceHandler) UnsubscribeFromService(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	serviceID := c.Param("id")
	
    var userService models.UserService
    if err := database.DB.Where("user_id = ? AND service_id = ?", userID, serviceID).First(&userService).Error; err != nil {
        c.Status(http.StatusNoContent)
        return
    }

    if err := database.DB.Delete(&userService).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to unsubscribe from service"})
        return
    }

    c.Status(http.StatusNoContent)
}

func (h *ServiceHandler) GetServiceActions(c *gin.Context) {
	serviceID := c.Param("id")
	
	var actions []models.Action
	if err := database.DB.Where("service_id = ? AND is_active = ?", serviceID, true).Find(&actions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch actions"})
		return
	}

	c.JSON(http.StatusOK, actions)
}

func (h *ServiceHandler) GetServiceReactions(c *gin.Context) {
	serviceID := c.Param("id")
	
	var reactions []models.Reaction
	if err := database.DB.Where("service_id = ? AND is_active = ?", serviceID, true).Find(&reactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch reactions"})
		return
	}

	c.JSON(http.StatusOK, reactions)
}
