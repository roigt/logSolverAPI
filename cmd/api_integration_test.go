package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"LogSolver/internal/monitoring"
	"LogSolver/internal/models"
	"LogSolver/internal/repository"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

type integrationApp struct {
	router *gin.Engine
	redis  *redis.Client
}

func TestAPIHealthReturnsDependencyStatus(t *testing.T) {
	app := newIntegrationApp(t)

	resp := performRequest(t, app.router, http.MethodGet, "/health", nil, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusOK)
	}

	var body struct {
		Status string            `json:"status"`
		Checks map[string]string `json:"checks"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if body.Status != "ok" {
		t.Fatalf("status body = %q, want %q", body.Status, "ok")
	}
	if body.Checks["database"] != "up" {
		t.Fatalf("database check = %q, want %q", body.Checks["database"], "up")
	}
	if body.Checks["redis"] != "up" {
		t.Fatalf("redis check = %q, want %q", body.Checks["redis"], "up")
	}
}

func TestAPIMetricsExposeRecordedRequests(t *testing.T) {
	app := newIntegrationApp(t)

	healthResp := performRequest(t, app.router, http.MethodGet, "/health", nil, nil)
	if healthResp.Code != http.StatusOK {
		t.Fatalf("health status = %d, want %d", healthResp.Code, http.StatusOK)
	}

	resp := performRequest(t, app.router, http.MethodGet, "/metrics", nil, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusOK)
	}

	var body struct {
		TotalRequests    uint64            `json:"total_requests"`
		RequestsByRoute  map[string]uint64 `json:"requests_by_route"`
		RequestsByStatus map[string]uint64 `json:"requests_by_status"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if body.TotalRequests == 0 {
		t.Fatal("total_requests = 0, want at least one recorded request")
	}
	if body.RequestsByRoute["GET /health"] == 0 {
		t.Fatalf("requests_by_route[GET /health] = %d, want > 0", body.RequestsByRoute["GET /health"])
	}
	if body.RequestsByStatus["200"] == 0 {
		t.Fatalf("requests_by_status[200] = %d, want > 0", body.RequestsByStatus["200"])
	}
}

func TestAPISwaggerReturnsHTML(t *testing.T) {
	app := newIntegrationApp(t)

	resp := performRequest(t, app.router, http.MethodGet, "/swagger", nil, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusOK)
	}

	contentType := resp.Header().Get("Content-Type")
	if !strings.Contains(contentType, "text/html") {
		t.Fatalf("content-type = %q, want text/html", contentType)
	}

	body := resp.Body.String()
	if !strings.Contains(body, "SwaggerUIBundle") {
		t.Fatalf("body = %q, want swagger ui html content", body)
	}
}

func TestAPISwaggerDocReturnsOpenAPIDocument(t *testing.T) {
	app := newIntegrationApp(t)

	resp := performRequest(t, app.router, http.MethodGet, "/swagger/doc.json", nil, nil)
	if resp.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusOK)
	}

	var body map[string]any
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if body["openapi"] != "3.0.3" {
		t.Fatalf("openapi = %v, want %q", body["openapi"], "3.0.3")
	}

	paths, ok := body["paths"].(map[string]any)
	if !ok {
		t.Fatalf("paths type = %T, want map[string]any", body["paths"])
	}
	if _, exists := paths["/analyze"]; !exists {
		t.Fatal("paths missing /analyze")
	}
	if _, exists := paths["/health"]; !exists {
		t.Fatal("paths missing /health")
	}
}

func TestAPIRegisterLoginAndAnalyzeCachedLog(t *testing.T) {
	app := newIntegrationApp(t)

	registerResp := performJSONRequest(t, app.router, http.MethodPost, "/register", models.UserDB{
		Name:     "Alice",
		Email:    "alice@example.com",
		Password: "secret-password",
	}, nil)

	if registerResp.Code != http.StatusOK {
		t.Fatalf("register status = %d, want %d", registerResp.Code, http.StatusOK)
	}

	var registeredUser models.UserResp
	if err := json.Unmarshal(registerResp.Body.Bytes(), &registeredUser); err != nil {
		t.Fatalf("unmarshal register response: %v", err)
	}

	if registeredUser.ID == 0 {
		t.Fatal("register response did not include a persisted user ID")
	}

	loginResp := performJSONRequest(t, app.router, http.MethodPost, "/login", models.UserReq{
		Name:     "Alice",
		Password: "secret-password",
	}, nil)

	if loginResp.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d", loginResp.Code, http.StatusOK)
	}

	var loginBody struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(loginResp.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("unmarshal login response: %v", err)
	}

	if loginBody.Token == "" {
		t.Fatal("login response did not include a token")
	}

	logLine := "ERROR cached database failure"
	if err := repository.CacheSolution(app.redis, logLine, "Base indisponible", "Relancer le service de base de donnees"); err != nil {
		t.Fatalf("seed cache solution: %v", err)
	}

	if duplicate := repository.IsDuplicate(app.redis, logLine); duplicate {
		t.Fatal("seed duplicate marker = true, want false on first write")
	}

	analyzeResp := performJSONRequest(t, app.router, http.MethodPost, "/analyze", models.LogRequest{
		Log: logLine,
	}, map[string]string{
		"Authorization": "Bearer " + loginBody.Token,
	})

	if analyzeResp.Code != http.StatusOK {
		t.Fatalf("analyze status = %d, want %d", analyzeResp.Code, http.StatusOK)
	}

	var analyzeBody struct {
		Cause    string `json:"cause"`
		Solution string `json:"solution"`
		Cached   bool   `json:"cached"`
	}
	if err := json.Unmarshal(analyzeResp.Body.Bytes(), &analyzeBody); err != nil {
		t.Fatalf("unmarshal analyze response: %v", err)
	}

	if !analyzeBody.Cached {
		t.Fatal("analyze response cached = false, want true")
	}
	if analyzeBody.Cause != "Base indisponible" {
		t.Fatalf("analyze cause = %q, want %q", analyzeBody.Cause, "Base indisponible")
	}
	if analyzeBody.Solution != "Relancer le service de base de donnees" {
		t.Fatalf("analyze solution = %q, want %q", analyzeBody.Solution, "Relancer le service de base de donnees")
	}
}

func TestAPIAnalyzeRequiresJWT(t *testing.T) {
	app := newIntegrationApp(t)

	resp := performJSONRequest(t, app.router, http.MethodPost, "/analyze", models.LogRequest{
		Log: "ERROR unauthorized access",
	}, nil)

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusUnauthorized)
	}

	var body models.AppError
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if body.Error != "Missing token" {
		t.Fatalf("error = %q, want %q", body.Error, "Missing token")
	}
}

func TestAPIAnalyzeRejectsInvalidJWT(t *testing.T) {
	app := newIntegrationApp(t)

	resp := performJSONRequest(t, app.router, http.MethodPost, "/analyze", models.LogRequest{
		Log: "ERROR invalid token",
	}, map[string]string{
		"Authorization": "Bearer invalid-token",
	})

	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusUnauthorized)
	}

	var body models.AppError
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if !strings.Contains(body.Error, "Invalid token") {
		t.Fatalf("error = %q, want invalid token message", body.Error)
	}
}

func TestAPILoginRejectsInvalidCredentials(t *testing.T) {
	app := newIntegrationApp(t)

	registerResp := performJSONRequest(t, app.router, http.MethodPost, "/register", models.UserDB{
		Name:     "bob",
		Email:    "bob@example.com",
		Password: "good-password",
	}, nil)
	if registerResp.Code != http.StatusOK {
		t.Fatalf("register status = %d, want %d", registerResp.Code, http.StatusOK)
	}

	loginResp := performJSONRequest(t, app.router, http.MethodPost, "/login", models.UserReq{
		Name:     "bob",
		Password: "bad-password",
	}, nil)

	if loginResp.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", loginResp.Code, http.StatusUnauthorized)
	}

	var body models.AppError
	if err := json.Unmarshal(loginResp.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if body.Error != "Invalid Credentials" {
		t.Fatalf("error = %q, want %q", body.Error, "Invalid Credentials")
	}
}

func TestAPIAnalyzeRejectsInvalidPayload(t *testing.T) {
	app := newIntegrationApp(t)

	registerResp := performJSONRequest(t, app.router, http.MethodPost, "/register", models.UserDB{
		Name:     "charlie",
		Email:    "charlie@example.com",
		Password: "secret-password",
	}, nil)
	if registerResp.Code != http.StatusOK {
		t.Fatalf("register status = %d, want %d", registerResp.Code, http.StatusOK)
	}

	loginResp := performJSONRequest(t, app.router, http.MethodPost, "/login", models.UserReq{
		Name:     "charlie",
		Password: "secret-password",
	}, nil)
	if loginResp.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d", loginResp.Code, http.StatusOK)
	}

	var loginBody struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(loginResp.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("unmarshal login response: %v", err)
	}

	resp := performJSONRequest(t, app.router, http.MethodPost, "/analyze", models.LogRequest{
		Log: "",
	}, map[string]string{
		"Authorization": "Bearer " + loginBody.Token,
	})

	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusBadRequest)
	}

	var body models.AppError
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if body.Error != "Invalid input" {
		t.Fatalf("error = %q, want %q", body.Error, "Invalid input")
	}
}

func TestAPIRegisterRejectsInvalidPayload(t *testing.T) {
	app := newIntegrationApp(t)

	resp := performRawJSONRequest(t, app.router, http.MethodPost, "/register", `{"name":`, nil)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusBadRequest)
	}

	var body models.AppError
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if !strings.Contains(body.Error, "Cannot parse user body") {
		t.Fatalf("error = %q, want parse error", body.Error)
	}
}

func TestAPIRegisterRejectsDuplicateUser(t *testing.T) {
	app := newIntegrationApp(t)

	payload := models.UserDB{
		Name:     "duplicate",
		Email:    "duplicate@example.com",
		Password: "secret-password",
	}

	firstResp := performJSONRequest(t, app.router, http.MethodPost, "/register", payload, nil)
	if firstResp.Code != http.StatusOK {
		t.Fatalf("first register status = %d, want %d", firstResp.Code, http.StatusOK)
	}

	resp := performJSONRequest(t, app.router, http.MethodPost, "/register", payload, nil)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", resp.Code, http.StatusBadRequest)
	}

	var body models.AppError
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if !strings.Contains(body.Error, "Cannot create user in DB") {
		t.Fatalf("error = %q, want repository create error", body.Error)
	}
}

func TestAPIRateLimitOnPublicEndpoints(t *testing.T) {
	app := newIntegrationApp(t)

	for i := 1; i <= 3; i++ {
		resp := performRawJSONRequest(t, app.router, http.MethodPost, "/login", `{"name":`, nil)
		if resp.Code != http.StatusBadRequest {
			t.Fatalf("attempt %d status = %d, want %d before rate limit", i, resp.Code, http.StatusBadRequest)
		}
	}

	resp := performRawJSONRequest(t, app.router, http.MethodPost, "/login", `{"name":`, nil)
	if resp.Code != http.StatusTooManyRequests {
		t.Fatalf("rate limited status = %d, want %d", resp.Code, http.StatusTooManyRequests)
	}

	var body models.AppError
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if !strings.Contains(body.Error, "Too many requests") {
		t.Fatalf("error = %q, want rate limit message", body.Error)
	}
}

func TestAPIProtectedRateLimitWithJWT(t *testing.T) {
	app := newIntegrationApp(t)

	registerResp := performJSONRequest(t, app.router, http.MethodPost, "/register", models.UserDB{
		Name:     "rate-limited",
		Email:    "rate-limited@example.com",
		Password: "secret-password",
	}, nil)
	if registerResp.Code != http.StatusOK {
		t.Fatalf("register status = %d, want %d", registerResp.Code, http.StatusOK)
	}

	loginResp := performJSONRequest(t, app.router, http.MethodPost, "/login", models.UserReq{
		Name:     "rate-limited",
		Password: "secret-password",
	}, nil)
	if loginResp.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d", loginResp.Code, http.StatusOK)
	}

	var loginBody struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(loginResp.Body.Bytes(), &loginBody); err != nil {
		t.Fatalf("unmarshal login response: %v", err)
	}

	logLine := "ERROR rate limit protected endpoint"
	if err := repository.CacheSolution(app.redis, logLine, "Cached cause", "Cached fix"); err != nil {
		t.Fatalf("seed cache solution: %v", err)
	}
	if duplicate := repository.IsDuplicate(app.redis, logLine); duplicate {
		t.Fatal("seed duplicate marker = true, want false on first write")
	}

	for i := 1; i <= 20; i++ {
		resp := performJSONRequest(t, app.router, http.MethodPost, "/analyze", models.LogRequest{
			Log: logLine,
		}, map[string]string{
			"Authorization": "Bearer " + loginBody.Token,
		})
		if resp.Code != http.StatusOK {
			t.Fatalf("attempt %d status = %d, want %d before protected rate limit", i, resp.Code, http.StatusOK)
		}
	}

	resp := performJSONRequest(t, app.router, http.MethodPost, "/analyze", models.LogRequest{
		Log: logLine,
	}, map[string]string{
		"Authorization": "Bearer " + loginBody.Token,
	})
	if resp.Code != http.StatusTooManyRequests {
		t.Fatalf("rate limited status = %d, want %d", resp.Code, http.StatusTooManyRequests)
	}

	var body models.AppError
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if body.Error != "Too many requests" {
		t.Fatalf("error = %q, want %q", body.Error, "Too many requests")
	}
}

func newIntegrationApp(t *testing.T) *integrationApp {
	t.Helper()
	gin.SetMode(gin.TestMode)
	t.Setenv("JWT_APP_KEY", "integration-secret")
	monitoring.Reset()

	redisServer := miniredis.RunT(t)
	redisClient := redis.NewClient(&redis.Options{
		Addr: redisServer.Addr(),
		DB:   0,
	})
	t.Cleanup(func() {
		_ = redisClient.Close()
		redisServer.Close()
	})

	store := &repository.DbStore{}
	dbPath := filepath.Join(t.TempDir(), "integration.sqlite")
	if err := store.OpenWithDSN(dbPath); err != nil {
		t.Fatalf("open sqlite store: %v", err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("close sqlite store: %v", err)
		}
	})

	return &integrationApp{
		router: newRouter(store, redisClient, time.Second, 3),
		redis:  redisClient,
	}
}

func performJSONRequest(t *testing.T, router http.Handler, method string, path string, body any, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal request body: %v", err)
	}

	return performRequest(t, router, method, path, payload, headers)
}

func performRawJSONRequest(t *testing.T, router http.Handler, method string, path string, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	return performRequest(t, router, method, path, []byte(body), headers)
}

func performRequest(t *testing.T, router http.Handler, method string, path string, body []byte, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.RemoteAddr = "127.0.0.1:12345"
	req.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
