package main

import (
	"LogSolver/internal/handler"
	"LogSolver/internal/middleware"
	"LogSolver/internal/monitoring"
	"LogSolver/internal/repository"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func newRouter(store repository.Store, redisClient *redis.Client, rateWindow time.Duration, rateLimit int) *gin.Engine {
	router := gin.Default()
	router.Use(monitoring.Middleware())

	router.GET("/health", handler.HealthHandler(store, redisClient))
	router.GET("/metrics", handler.MetricsHandler())
	router.GET("/swagger", handler.SwaggerUIHandler())
	router.GET("/swagger/doc.json", handler.SwaggerDocHandler())

	//routes publiques
	router.POST("/login", middleware.RateLimitGeneral(redisClient, rateLimit, rateWindow), handler.HandleTokenCreate(store))
	router.POST("/register", middleware.RateLimitGeneral(redisClient, rateLimit, rateWindow), handler.HandleUserCreate(store))

	//groupe privé
	protected := router.Group("/")
	protected.Use(middleware.LoggedOnly())
	protected.Use(middleware.RateLimitMiddleware())
	protected.POST("/analyze", handler.AnalyzeHandler(redisClient))

	return router
}
