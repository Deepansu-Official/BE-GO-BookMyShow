// Package controllers holds all controller functions
package controllers

import (
	"net/http"

	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/database"
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/internal/service"
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/utils"

	"github.com/gin-gonic/gin"
)

// HealthCheck controller handles health check endpoint
// Return 200 if the database and the server are ok
func HealthCheck(c *gin.Context) {
	sqlDB, err := database.DB.DB()

	if err != nil {
		c.JSON(http.StatusInternalServerError, utils.GeneralError(database.ErrDatabaseUnavailable))
		return
	}

	if err := sqlDB.Ping(); err != nil {
		c.JSON(http.StatusServiceUnavailable, utils.GeneralError(database.ErrDatabaseUnreachable))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":   "active",
		"database": "connected",
	})
}

// BaseController holds the dependencies for dependency injection
type BaseController struct {

	// Auth service is the pointer to the auth service instance
	authService *service.AuthService
}

// NewBaseController is the constructor for the base controller
func NewBaseController(authServ *service.AuthService) *BaseController {
	return &BaseController{authService: authServ}
}

// TestAuth is a method for BaseController
// It is a sample endpoint to test if the authentication flow is working
// It creates a token with a random id and returns it to the user
func (ctrl *BaseController) TestAuth(c *gin.Context) {
	token, _ := ctrl.authService.CreateToken(1131434)

	c.JSON(200, gin.H{
		"status":  "UP",
		"token":   token,
		"message": "Welcome to BookMyShow API",
	})
}
