package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"LogSolver/internal/models"

	"github.com/gin-gonic/gin"
	jwtv5 "github.com/golang-jwt/jwt/v5"
)

func TestLoggedOnlyRejectsMissingToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/protected", LoggedOnly(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rece := httptest.NewRecorder()

	router.ServeHTTP(rece, req)

	if rece.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rece.Code, http.StatusUnauthorized)
	}

	var got models.AppError
	if err := json.Unmarshal(rece.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if got.Error != "Missing token" {
		t.Fatalf("error = %q, want %q", got.Error, "Missing token")
	}
	if got.Code != http.StatusUnauthorized {
		t.Fatalf("code = %d, want %d", got.Code, http.StatusUnauthorized)
	}
	if got.Success {
		t.Fatal("success = true, want false")
	}
}

func TestLoggedOnlyAllowsValidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const secret = "test-secret"
	t.Setenv("JWT_APP_KEY", secret)

	tokenString := signedToken(t, secret)

	router := gin.New()
	router.GET("/protected", LoggedOnly(), func(c *gin.Context) {
		claims, ok := c.Get("jwt_claims")
		if !ok {
			c.Status(http.StatusInternalServerError)
			return
		}
		if claims != tokenString {
			c.Status(http.StatusInternalServerError)
			return
		}
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
}

func TestLoggedOnlyRejectsInvalidToken(t *testing.T) {
	gin.SetMode(gin.TestMode)
	t.Setenv("JWT_APP_KEY", "test-secret")

	router := gin.New()
	router.GET("/protected", LoggedOnly(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer invalid-token")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}

	var got models.AppError
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if got.Error == "" || got.Error == "Missing token" {
		t.Fatalf("error = %q, want invalid token message", got.Error)
	}
}

func TestRateLimitMiddlewareReturnsErrorWhenClaimsMissing(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resetUsers()

	router := gin.New()
	router.GET("/limited", RateLimitMiddleware(), func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/limited", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}

	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if got["error"] != "claims missing" {
		t.Fatalf("error = %q, want %q", got["error"], "claims missing")
	}
}

func TestRateLimitMiddlewareAllowsRequestWhenClaimsExist(t *testing.T) {
	gin.SetMode(gin.TestMode)
	resetUsers()

	router := gin.New()
	router.GET("/limited",
		func(c *gin.Context) {
			c.Set("jwt_claims", "test-user")
			c.Next()
		},
		RateLimitMiddleware(),
		func(c *gin.Context) {
			c.Status(http.StatusNoContent)
		},
	)

	req := httptest.NewRequest(http.MethodGet, "/limited", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNoContent)
	}
}

func TestPruneInactiveUsersRemovesExpiredEntriesOnly(t *testing.T) {
	resetUsers()
	now := time.Now()

	mu.Lock()
	users["active"] = &client{
		limiter:  nil,
		lastSeen: now.Add(-4 * time.Minute),
	}
	users["expired"] = &client{
		limiter:  nil,
		lastSeen: now.Add(-6 * time.Minute),
	}
	mu.Unlock()

	pruneInactiveUsers(now, 5*time.Minute)

	mu.Lock()
	defer mu.Unlock()

	if _, ok := users["expired"]; ok {
		t.Fatal("expired user still present after pruneInactiveUsers")
	}
	if _, ok := users["active"]; !ok {
		t.Fatal("active user removed by pruneInactiveUsers")
	}
}

func signedToken(t *testing.T, secret string) string {
	t.Helper()

	token := jwtv5.NewWithClaims(jwtv5.SigningMethodHS256, jwtv5.MapClaims{
		"username": "alice",
		"exp":      time.Now().Add(time.Hour).Unix(),
		"iat":      time.Now().Unix(),
		"iss":      "http://localhost:8002/",
		"aud":      "your-api-identifier",
	})

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	return tokenString
}

func resetUsers() {
	mu.Lock()
	defer mu.Unlock()
	users = make(map[interface{}]*client)
}
