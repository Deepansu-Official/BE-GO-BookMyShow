package main

import (
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/database"
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/internal/api/v1"
	"github.com/Deepansu-Official/BE-BOOKMYSHOW-GO/internal/config"
	"github.com/gin-gonic/gin"
)

func main() {
	serverConfig := config.MustLoad()

	database.ConnectDatabase(serverConfig.DatabaseURL)

	var router *gin.Engine = gin.Default()

	apiv1.Setup(router, serverConfig)

	router.Run(serverConfig.Address)

}
