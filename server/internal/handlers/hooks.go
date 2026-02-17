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
type HookHandler struct {
	jwtManager *auth.JWTManager
}

func NewHookHandler(jwtManager *auth.JWTManager) *HookHandler {
	return &HookHandler{
		jwtManager: jwtManager,
	}
}

func (h *HookHandler) GetHooks(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var hooks []models.Hook
	if err := database.DB.Where("area_id IN (SELECT id FROM areas WHERE user_id = ?)", userID).
		Preload("Area").
		Preload("Area.Action").
		Preload("Area.Reaction").
		Preload("Area.Action.Service").
		Preload("Area.Reaction.Service").
		Find(&hooks).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch hooks"})
		return
	}

	c.JSON(http.StatusOK, hooks)
}

func (h *HookHandler) GetHook(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	hookID := c.Param("id")
	
	var hook models.Hook
	if err := database.DB.Where("id = ? AND area_id IN (SELECT id FROM areas WHERE user_id = ?)", hookID, userID).
		Preload("Area").
		Preload("Area.Action").
		Preload("Area.Reaction").
		Preload("Area.Action.Service").
		Preload("Area.Reaction.Service").
		First(&hook).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Hook not found"})
		return
	}

	c.JSON(http.StatusOK, hook)
}

func (h *HookHandler) GetHookExecutions(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	hookID := c.Param("id")
	
	var hook models.Hook
	if err := database.DB.Where("id = ? AND area_id IN (SELECT id FROM areas WHERE user_id = ?)", hookID, userID).First(&hook).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Hook not found"})
		return
	}

	var executions []models.HookExecution
	if err := database.DB.Where("hook_id = ?", hookID).Order("created_at DESC").Limit(100).Find(&executions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch executions"})
		return
	}

	c.JSON(http.StatusOK, executions)
}

func (h *HookHandler) CreateHook(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	areaID := c.Param("areaId")
	
	var area models.Area
	if err := database.DB.Where("id = ? AND user_id = ?", areaID, userID).First(&area).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Area not found"})
		return
	}

	var existingHook models.Hook
	if err := database.DB.Where("area_id = ?", areaID).First(&existingHook).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "Hook already exists for this area"})
		return
	}

	hook := models.Hook{
		ID:        uuid.New(),
		AreaID:    area.ID,
		IsActive:  true,
		LastCheck: time.Now(),
		NextCheck: time.Now().Add(1 * time.Minute),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := database.DB.Create(&hook).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create hook"})
		return
	}

	database.DB.Preload("Area").Preload("Area.Action").Preload("Area.Reaction").First(&hook)

	c.JSON(http.StatusCreated, hook)
}

func (h *HookHandler) UpdateHook(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	hookID := c.Param("id")
	
	var hook models.Hook
	if err := database.DB.Where("id = ? AND area_id IN (SELECT id FROM areas WHERE user_id = ?)", hookID, userID).First(&hook).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Hook not found"})
		return
	}

	var req struct {
		IsActive *bool `json:"is_active"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.IsActive != nil {
		hook.IsActive = *req.IsActive
	}
	hook.UpdatedAt = time.Now()

	if err := database.DB.Save(&hook).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update hook"})
		return
	}

	database.DB.Preload("Area").Preload("Area.Action").Preload("Area.Reaction").First(&hook)

	c.JSON(http.StatusOK, hook)
}

func (h *HookHandler) DeleteHook(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	hookID := c.Param("id")
	
	var hook models.Hook
	if err := database.DB.Where("id = ? AND area_id IN (SELECT id FROM areas WHERE user_id = ?)", hookID, userID).First(&hook).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Hook not found"})
		return
	}

	if err := database.DB.Delete(&hook).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete hook"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Hook deleted successfully"})
}

func (h *HookHandler) GetSystemStatus(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	var areasCount int64
	database.DB.Model(&models.Area{}).Where("user_id = ?", userID).Count(&areasCount)

	var hooksCount int64
	database.DB.Model(&models.Hook{}).Where("area_id IN (SELECT id FROM areas WHERE user_id = ?) AND is_active = ?", userID, true).Count(&hooksCount)

	var executionsCount int64
	database.DB.Model(&models.AreaExecution{}).Where("area_id IN (SELECT id FROM areas WHERE user_id = ?)", userID).Count(&executionsCount)

	var recentExecutions []models.AreaExecution
	database.DB.Where("area_id IN (SELECT id FROM areas WHERE user_id = ?)", userID).
		Order("created_at DESC").
		Limit(10).
		Find(&recentExecutions)

	status := gin.H{
		"areas_count":      areasCount,
		"hooks_count":      hooksCount,
		"executions_count": executionsCount,
		"recent_executions": recentExecutions,
		"system_time":      time.Now(),
	}

	c.JSON(http.StatusOK, status)
}
