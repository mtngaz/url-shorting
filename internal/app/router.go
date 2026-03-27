package app

import (
	"net/http"
	"time"
	"url-shorting/internal/config"
	"url-shorting/internal/handlers"
	"url-shorting/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	_ "url-shorting/docs" // Swagger docs
)

func newRouter(cfg *config.Config, handler *handlers.ShortenerHandler) *gin.Engine {
	router := gin.New()

	router.Use(middleware.RequestIDKeyMiddleware())
	router.Use(middleware.LoggerMiddleware())
	router.Use(gin.Recovery())
	router.Use(middleware.RateLimiterMiddleware(
		cfg.RateLimit.RequestsPerSecond,
		cfg.RateLimit.Burst))

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.POST("/shorten", handler.Shorten)
	router.GET("/:code", handler.Redirect)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Unix(),
		})
	})

	return router
}
