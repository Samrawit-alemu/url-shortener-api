package router

import (
	"urlshortener/Delivery/handler"

	"github.com/gin-gonic/gin"
)

func SetupRouter(urlHandler *handler.URLHandler) *gin.Engine {
	router := gin.Default()

	// urlHandler := handler.NewURLHandler(urlUsecase)

	router.POST("/shorten", urlHandler.CreateShortLink)
	router.GET("/:shortcode", urlHandler.RedirectShortLink)

	return router
}
