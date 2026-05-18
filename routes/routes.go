package routes

import (
	"whitelist/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {
	v1 := router.Group("/whitelist")
	{
		v1.POST("/", controllers.CreateEntry)
		v1.GET("/", controllers.GetAllEntries)
		v1.GET("/:msisdn", controllers.GetEntryByMSISDN)
		v1.PUT("/:msisdn", controllers.UpdateEntryByMSISDN)
		v1.DELETE("/:msisdn", controllers.DeleteEntryByMSISDN)
	}
}
