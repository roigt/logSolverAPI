package handler

import (
	"LogSolver/internal/models"
	"LogSolver/internal/repository"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func HandleTokenCreate(store repository.Store) gin.HandlerFunc {

	type response struct {
		Token string `json:"token"`
	}

	return func(c *gin.Context) {

		var user models.UserReq
		if err := c.ShouldBindJSON(&user); err != nil {
			msg := fmt.Sprintf("Cannot parse login body: %v", err)
			log.Println(msg)

			c.JSON(http.StatusBadRequest, models.AppError{
				Success: false,
				Error:   msg,
				Code:    http.StatusBadRequest,
			})
			return
		}

		// vérification des identifiants
		isValid := store.VerifyUserCredentialsSecure(&user)

		if !isValid {
			msg := "Invalid Credentials"
			c.JSON(http.StatusUnauthorized, models.AppError{
				Success: false,
				Error:   msg,
				Code:    http.StatusUnauthorized,
			})
			return
		}

		//  génération  du JWT
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"username": user.Name,
			"exp":      time.Now().Add(time.Hour).Unix(),
			"iat":      time.Now().Unix(),
			"iss":      "http://localhost:8002/",
			"aud":      "your-api-identifier",
		})

		JwtAppKey := os.Getenv("JWT_APP_KEY")

		tokenStr, err := token.SignedString([]byte(JwtAppKey))
		if err != nil {
			msg := fmt.Sprintf("Cannot generate JWT: %v", err)
			log.Println(msg)

			c.JSON(http.StatusInternalServerError, models.AppError{
				Success: false,
				Error:   msg,
				Code:    http.StatusInternalServerError,
			})
			return
		}

		c.JSON(http.StatusOK, response{Token: tokenStr})
	}
}
