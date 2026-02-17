package handlers

import (
    "net/http"
    "time"

    "area-server/internal/database"
    "area-server/internal/models"

    "github.com/gin-gonic/gin"
)

type AboutHandler struct{}

func NewAboutHandler() *AboutHandler {
	return &AboutHandler{}
}

type AboutResponse struct {
	Client struct {
		Host string `json:"host"`
	} `json:"client"`
	Server struct {
		CurrentTime int64      `json:"current_time"`
		Services    []Service  `json:"services"`
	} `json:"server"`
}

type Service struct {
	Name      string    `json:"name"`
	Actions   []Action  `json:"actions"`
	Reactions []Reaction `json:"reactions"`
}

type Action struct {
    Name        string                 `json:"name"`
    Description string                 `json:"description"`
}

type Reaction struct {
    Name        string                 `json:"name"`
    Description string                 `json:"description"`
}

func (h *AboutHandler) GetAbout(c *gin.Context) {
	clientIP := c.ClientIP()
	
	currentTime := time.Now().Unix()
	
	var services []models.Service
	if err := database.DB.Where("is_active = ?", true).
		Preload("Actions", "is_active = ?", true).
		Preload("Reactions", "is_active = ?", true).
		Find(&services).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch services"})
		return
	}
	
	responseServices := make([]Service, len(services))
    for i, service := range services {
        responseServices[i] = Service{
            Name: service.Name,
            Actions: make([]Action, len(service.Actions)),
            Reactions: make([]Reaction, len(service.Reactions)),
        }
        
        for j, action := range service.Actions {
            responseServices[i].Actions[j] = Action{
                Name:        action.Name,
                Description: action.Description,
            }
        }
        
        for j, reaction := range service.Reactions {
            responseServices[i].Reactions[j] = Reaction{
                Name:        reaction.Name,
                Description: reaction.Description,
            }
        }
    }
	
	response := AboutResponse{
		Client: struct {
			Host string `json:"host"`
		}{
			Host: clientIP,
		},
		Server: struct {
			CurrentTime int64      `json:"current_time"`
			Services    []Service  `json:"services"`
		}{
			CurrentTime: currentTime,
			Services:    responseServices,
		},
	}
	
	c.JSON(http.StatusOK, response)
}
