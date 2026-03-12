package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/internal/service"
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/utils"
	"github.com/gin-gonic/gin"
)

var (
	// Error message - If authorization header is empty
	ErrAuthHeaderRequired = errors.New("Authorization header is required")

	// Error message - If authorization header is of wrong format
	ErrInvalidTokenHeaderFormat = errors.New("Authorization header must be Bearer <token>")

	// Error message - If access token passed is invalid
	ErrInvalidToken = errors.New("Invalid or expired token")
)

// AuthMiddleware - Middleware to handle authentication of the user
// Receives access token in authorization header , validates it
// If validated -> request moves further
// Else send unauthorized in response
func AuthMiddleware(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get the Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, utils.GeneralError(ErrAuthHeaderRequired))
			c.Abort()
			return
		}

		// Check for "Bearer <token>" format
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, utils.GeneralError(ErrInvalidTokenHeaderFormat))
			c.Abort()
			return
		}

		// Validate the token using the Service
		userID, err := authService.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, utils.GeneralError(ErrInvalidToken))
			c.Abort()
			return
		}

		c.Set("userID", userID)
		c.Next()
	}
}
