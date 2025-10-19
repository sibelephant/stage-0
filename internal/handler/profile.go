package handler

import (
	"fmt"
	"net/http"
	"time"

	"stage-0/internal/config"
	"stage-0/internal/models"
	"stage-0/internal/service"

	"github.com/gin-gonic/gin"
)

// ProfileHandler handles profile-related requests
type ProfileHandler struct {
	catFactService *service.CatFactService
	config         *config.Config
}

// NewProfileHandler creates a new ProfileHandler instance
func NewProfileHandler(catFactService *service.CatFactService, cfg *config.Config) *ProfileHandler {
	return &ProfileHandler{
		catFactService: catFactService,
		config:         cfg,
	}
}

// GetProfile handles the GET /me endpoint
func (h *ProfileHandler) GetProfile(c *gin.Context) {
	// Fetch a fresh cat fact for each request
	catFact, err := h.catFactService.FetchCatFact()
	if err != nil {
		// Log the error
		fmt.Printf("Error fetching cat fact: %v\n", err)

		// Return error response
		c.JSON(http.StatusServiceUnavailable, models.ErrorResponse{
			Status:  "error",
			Message: "Failed to fetch cat fact from external API",
		})
		return
	}

	// Build the response
	response := models.ProfileResponse{
		Status: "success",
		User: models.User{
			Email: h.config.UserEmail,
			Name:  h.config.UserName,
			Stack: "Go/Gin",
		},
		Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		Fact:      catFact,
	}

	c.JSON(http.StatusOK, response)
}
