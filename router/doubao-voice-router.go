package router

import (
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/middleware"
	"github.com/gin-gonic/gin"
)

func SetDoubaoVoiceRouter(router *gin.Engine) {
	voiceRouter := router.Group("/v1/audio/voices")
	voiceRouter.Use(middleware.RouteTag("relay"))
	voiceRouter.Use(middleware.TokenAuth())
	{
		voiceRouter.GET("", controller.DoubaoVoiceList)
		voiceRouter.GET("/clone", controller.DoubaoVoiceList)
		voiceRouter.GET("/:id", controller.DoubaoVoiceList)
		voiceRouter.POST("/clone", controller.DoubaoVoiceClone)
	}
}
