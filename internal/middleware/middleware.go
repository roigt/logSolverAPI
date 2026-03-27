package middleware

import (
	"LogSolver/internal/models"
	"net/http"
	_ "net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/lestrrat-go/jwx/jwa"
	"github.com/lestrrat-go/jwx/jwt"
)

func LoggedOnly() gin.HandlerFunc {
	jwtAppKey := []byte(os.Getenv("JWT_APP_KEY"))
	issuerURL, _ := url.Parse("http://localhost:8002/")

	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			msg := "Missing token"
			c.AbortWithStatusJSON(401, models.AppError{
				Success: false,
				Error:   msg,
				Code:    http.StatusUnauthorized,
			})
			return
		}

		tokenString := strings.TrimSpace(strings.TrimPrefix(authHeader, "Bearer"))

		token, err := jwt.Parse(
			[]byte(tokenString),
			jwt.WithVerify(jwa.HS256, jwtAppKey),
			jwt.WithIssuer(issuerURL.String()),
			jwt.WithAudience("your-api-identifier"),
		)

		if err != nil {
			msg := "Invalid token " + err.Error()
			c.AbortWithStatusJSON(401, models.AppError{
				Success: false,
				Error:   msg,
				Code:    http.StatusUnauthorized,
			})
			return
		}

		if time.Now().After(token.Expiration()) {
			msg := "Token expired"
			c.AbortWithStatusJSON(401, models.AppError{
				Success: false,
				Error:   msg,
				Code:    http.StatusUnauthorized,
			})
			return
		}

		// token valide alors ajouter claims dans le contexte
		c.Set("jwt_claims", tokenString)
		c.Next()
	}
}
