package handler

import (
	"LogSolver/internal/models"
	"LogSolver/internal/repository"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func HandleUserCreate(store repository.Store) gin.HandlerFunc {
	return func(c *gin.Context) {

		var req models.UserDB

		if err := c.ShouldBindJSON(&req); err != nil {
			log.Println("Cannot parse user body:", err)
			msg := "Cannot parse user body: " + err.Error()
			c.JSON(http.StatusBadRequest, models.AppError{
				Success: false,
				Error:   msg,
				Code:    http.StatusBadRequest,
			})

			return
		}

		if err := store.CreateUser(&req); err != nil {
			log.Printf("Cannot create user in DB: %v", err)
			msg := "Cannot create user in DB: " + err.Error()
			c.JSON(http.StatusBadRequest, models.AppError{
				Success: false,
				Error:   msg,
				Code:    http.StatusBadRequest,
			})
			return
		}

		resp := mapUserToJson(&req)

		c.JSON(http.StatusOK, resp)
	}
}

func mapUserToJson(u *models.UserDB) models.UserResp {
	return models.UserResp{
		ID:    u.ID,
		Name:  u.Name,
		Email: u.Email,
	}
}
