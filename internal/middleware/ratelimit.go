package middleware

import (
	"LogSolver/internal/models"
	"LogSolver/internal/repository"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"golang.org/x/time/rate"
)

type client struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

var (
	users = make(map[interface{}]*client)
	mu    sync.Mutex
)

func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {

		token, ok := c.Get("jwt_claims")
		if !ok {
			c.JSON(500, gin.H{"error": "claims missing"})
			return
		}

		mu.Lock()

		if _, exists := users[token]; !exists {
			users[token] = &client{
				limiter:  rate.NewLimiter(1, 20), // 10 req/sec, burst 20
				lastSeen: time.Now(),
			}
		}

		Client := users[token]
		Client.lastSeen = time.Now()
		limiter := Client.limiter

		mu.Unlock()

		if !limiter.Allow() {
			msg := "Too many requests"
			c.AbortWithStatusJSON(http.StatusTooManyRequests, models.AppError{
				Success: false,
				Error:   msg,
				Code:    http.StatusBadRequest,
			})
			return
		}

		c.Next()
	}
}

// CleanupUsers lancer le nettoyage toute les 3 minutes
func CleanupUsers() {
	for {
		time.Sleep(3 * time.Minute)
		pruneInactiveUsers(time.Now(), 5*time.Minute)
	}
}

// Nettoyer la liste des utilisateurs avec certain temps d'inactivité
func pruneInactiveUsers(now time.Time, maxIdle time.Duration) {
	mu.Lock()
	defer mu.Unlock()

	for token, Client := range users {
		if now.Sub(Client.lastSeen) > maxIdle {
			delete(users, token)
		}
	}
}

func RateLimitGeneral(redisClient *redis.Client, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP() // récupérer l'IP du client
		key := fmt.Sprintf("rate:%s", ip)

		// incrémente le compteur
		count, err := redisClient.Incr(repository.Ctx, key).Result()
		if err != nil {
			msg := "Internal server error"
			c.AbortWithStatusJSON(http.StatusInternalServerError, models.AppError{
				Success: false,
				Error:   msg,
				Code:    http.StatusInternalServerError,
			})
			return
		}

		// si c’est la première requête, on fixe la durée d'expiration
		if count == 1 {
			redisClient.Expire(repository.Ctx, key, window)
		}

		if count > int64(limit) {
			msg := fmt.Sprintf("Too many requests. Limit is %d per %s", limit, window)
			c.AbortWithStatusJSON(http.StatusTooManyRequests, models.AppError{
				Success: false,
				Error:   msg,
				Code:    http.StatusTooManyRequests,
			})
			return
		}

		c.Next()
	}
}
