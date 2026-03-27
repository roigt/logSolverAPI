package handler

import (
	"LogSolver/internal/models"
	"LogSolver/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func AnalyzeHandler(rdb *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req models.LogRequest

		if err := c.ShouldBindJSON(&req); err != nil || req.Log == "" {
			msg := "Invalid input"
			c.JSON(http.StatusBadRequest, models.AppError{
				Success: false,
				Error:   msg,
				Code:    http.StatusBadRequest,
			})
			return
		}

		result, cached := service.AnalyseLogs(req.Log, rdb)

		c.JSON(http.StatusOK, gin.H{
			"cause":    result.Cause,
			"solution": result.Solution,
			"cached":   cached,
		})
	}
}
