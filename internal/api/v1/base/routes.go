package base

import (
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/controllers"
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/internal/service"
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/middleware"

	"github.com/gin-gonic/gin"
)

// BaseRoutes - Adds the base routes (common) to the router group
func BaseRoutes(routerGroup *gin.RouterGroup, authServ *service.AuthService) {
	baseCtrlr := controllers.NewBaseController(authServ)

	routerGroup.GET(HealthCheckEndpoint, controllers.HealthCheck)

	// Auth Testing endpoints
	// TODO : Replace with real endpoints in upcoming PRs
	routerGroup.GET("/test", baseCtrlr.TestAuth)

	routerGroup.Use(middleware.AuthMiddleware(authServ))
	{
		routerGroup.GET("/testauth", controllers.HealthCheck)
	}
}
