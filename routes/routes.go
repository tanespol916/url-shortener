package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/tanespol916/go-url-shortener/controllers"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.POST("/shorten", controllers.ShortenURL)
	r.GET("/:code", controllers.Redirect)
	r.GET("/stats/:code", controllers.GetStats)

	return r
}
