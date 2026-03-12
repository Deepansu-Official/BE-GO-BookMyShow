package apiv1

import (
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/internal/api/v1/base"
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/internal/config"
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/internal/service"

	"github.com/gin-gonic/gin"
)

// Setup - Adds all required routes to the route engine
func Setup(r *gin.Engine, cfg *config.Config) {
	version := r.Group(ApiV1)

	authService := service.NewAuthService(cfg)

	base.BaseRoutes(version, authService)
}
