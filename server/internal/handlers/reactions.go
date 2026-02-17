package handlers

import (
	"net/http"

	"area-server/internal/database"
	"area-server/internal/models"
	"area-server/pkg/auth"

	"github.com/gin-gonic/gin"
)

type ReactionHandler struct {
	jwtManager *auth.JWTManager
}

func NewReactionHandler(jwtManager *auth.JWTManager) *ReactionHandler {
	return &ReactionHandler{
		jwtManager: jwtManager,
	}
}

func (h *ReactionHandler) GetReactions(c *gin.Context) {
	var reactions []models.Reaction
	if err := database.DB.Where("is_active = ? AND name <> ?", true, "reply_to_email").Preload("Service").Find(&reactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch reactions"})
		return
	}

	c.JSON(http.StatusOK, reactions)
}

func (h *ReactionHandler) GetReaction(c *gin.Context) {
	reactionID := c.Param("id")
	
	var reaction models.Reaction
	if err := database.DB.Where("id = ? AND is_active = ?", reactionID, true).Preload("Service").First(&reaction).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Reaction not found"})
		return
	}

	c.JSON(http.StatusOK, reaction)
}

func (h *ReactionHandler) GetReactionsByService(c *gin.Context) {
	serviceID := c.Param("serviceId")
	
	var reactions []models.Reaction
	if err := database.DB.Where("service_id = ? AND is_active = ? AND name <> ?", serviceID, true, "reply_to_email").Preload("Service").Find(&reactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch reactions"})
		return
	}

	c.JSON(http.StatusOK, reactions)
}

func (h *ReactionHandler) GetUserReactions(c *gin.Context) {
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
		c.JSON(http.StatusOK, []models.Reaction{})
		return
	}

	serviceIDs := make([]string, len(userServices))
	for i, us := range userServices {
		serviceIDs[i] = us.ServiceID.String()
	}

	var reactions []models.Reaction
	if err := database.DB.Where("service_id IN ? AND is_active = ? AND name <> ?", serviceIDs, true, "reply_to_email").Preload("Service").Find(&reactions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch reactions"})
		return
	}

	c.JSON(http.StatusOK, reactions)
}
