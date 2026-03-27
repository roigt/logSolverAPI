package handler

import (
	"LogSolver/internal/monitoring"
	"LogSolver/internal/repository"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

func HealthHandler(store repository.Store, redisClient *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		response := gin.H{
			"status": "ok",
			"time":   time.Now().UTC().Format(time.RFC3339),
			"checks": gin.H{
				"database": "up",
				"redis":    "up",
			},
		}

		statusCode := http.StatusOK

		if err := store.Health(); err != nil {
			statusCode = http.StatusServiceUnavailable
			response["status"] = "degraded"
			response["checks"].(gin.H)["database"] = "down"
			response["database_error"] = err.Error()
		}

		if err := redisClient.Ping(repository.Ctx).Err(); err != nil {
			statusCode = http.StatusServiceUnavailable
			response["status"] = "degraded"
			response["checks"].(gin.H)["redis"] = "down"
			response["redis_error"] = err.Error()
		}

		c.JSON(statusCode, response)
	}
}

func MetricsHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, monitoring.Current())
	}
}

func SwaggerUIHandler() gin.HandlerFunc {
	const html = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
  <title>LogSolver Swagger</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = function () {
      SwaggerUIBundle({
        url: '/swagger/doc.json',
        dom_id: '#swagger-ui',
        deepLinking: true,
        presets: [SwaggerUIBundle.presets.apis],
        layout: 'BaseLayout'
      });
    };
  </script>
</body>
</html>`

	return func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(html))
	}
}

func SwaggerDocHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"openapi": "3.0.3",
			"info": gin.H{
				"title":       "LogSolver API",
				"version":     "1.0.0",
				"description": "API de diagnostic de logs avec authentification JWT, cache Redis, health check et metrics.",
			},
			"servers": []gin.H{
				{"url": "http://localhost:8002"},
			},
			"paths": gin.H{
				"/health": gin.H{
					"get": gin.H{
						"summary":     "Verifie que l'API et ses dependances principales fonctionnent",
						"tags":        []string{"System"},
						"responses":   gin.H{"200": gin.H{"description": "Application operationnelle"}, "503": gin.H{"description": "Dependance indisponible"}},
						"operationId": "healthCheck",
					},
				},
				"/metrics": gin.H{
					"get": gin.H{
						"summary":     "Retourne les statistiques HTTP en memoire",
						"tags":        []string{"System"},
						"responses":   gin.H{"200": gin.H{"description": "Statistiques de l'application"}},
						"operationId": "getMetrics",
					},
				},
				"/swagger": gin.H{
					"get": gin.H{
						"summary":     "Affiche l'interface Swagger UI",
						"tags":        []string{"System"},
						"responses":   gin.H{"200": gin.H{"description": "Interface Swagger"}},
						"operationId": "swaggerUI",
					},
				},
				"/register": gin.H{
					"post": gin.H{
						"summary":     "Cree un utilisateur",
						"tags":        []string{"Auth"},
						"operationId": "registerUser",
						"requestBody": jsonBodyRef("#/components/schemas/UserRegisterRequest"),
						"responses":   gin.H{"200": gin.H{"description": "Utilisateur cree"}, "400": gin.H{"description": "Requete invalide"}},
					},
				},
				"/login": gin.H{
					"post": gin.H{
						"summary":     "Authentifie un utilisateur et retourne un JWT",
						"tags":        []string{"Auth"},
						"operationId": "loginUser",
						"requestBody": jsonBodyRef("#/components/schemas/UserLoginRequest"),
						"responses":   gin.H{"200": gin.H{"description": "JWT genere"}, "401": gin.H{"description": "Identifiants invalides"}},
					},
				},
				"/analyze": gin.H{
					"post": gin.H{
						"summary":     "Analyse une ligne de log",
						"tags":        []string{"Logs"},
						"operationId": "analyzeLog",
						"security":    []gin.H{{"BearerAuth": []string{}}},
						"requestBody": jsonBodyRef("#/components/schemas/LogRequest"),
						"responses":   gin.H{"200": gin.H{"description": "Analyse retournee"}, "400": gin.H{"description": "Entree invalide"}, "401": gin.H{"description": "JWT invalide ou absent"}},
					},
				},
			},
			"components": gin.H{
				"securitySchemes": gin.H{
					"BearerAuth": gin.H{
						"type":         "http",
						"scheme":       "bearer",
						"bearerFormat": "JWT",
					},
				},
				"schemas": gin.H{
					"UserRegisterRequest": gin.H{
						"type": "object",
						"required": []string{
							"name",
							"email",
							"password",
						},
						"properties": gin.H{
							"name":     gin.H{"type": "string", "example": "alice"},
							"email":    gin.H{"type": "string", "example": "alice@example.com"},
							"password": gin.H{"type": "string", "example": "secret-password"},
						},
					},
					"UserLoginRequest": gin.H{
						"type": "object",
						"required": []string{
							"name",
							"password",
						},
						"properties": gin.H{
							"name":     gin.H{"type": "string", "example": "alice"},
							"password": gin.H{"type": "string", "example": "secret-password"},
						},
					},
					"LogRequest": gin.H{
						"type": "object",
						"required": []string{
							"log",
						},
						"properties": gin.H{
							"log": gin.H{"type": "string", "example": "ERROR dial tcp 127.0.0.1:5432: connection refused"},
						},
					},
				},
			},
		})
	}
}

func jsonBodyRef(ref string) gin.H {
	return gin.H{
		"required": true,
		"content": gin.H{
			"application/json": gin.H{
				"schema": gin.H{
					"$ref": ref,
				},
			},
		},
	}
}
