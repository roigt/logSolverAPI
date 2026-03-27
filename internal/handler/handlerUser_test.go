package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"LogSolver/internal/models"

	"github.com/gin-gonic/gin"
)

type stubStore struct {
	createUserFn func(u *models.UserDB) error
}

func (s *stubStore) Open() error {
	return nil
}

func (s *stubStore) Close() error {
	return nil
}

func (s *stubStore) Health() error {
	return nil
}

func (s *stubStore) GetUsers() ([]*models.UserResp, error) {
	return nil, nil
}

func (s *stubStore) CreateUser(u *models.UserDB) error {
	if s.createUserFn != nil {
		return s.createUserFn(u)
	}
	return nil
}

func (s *stubStore) GetUserById(idUser int64) (*models.UserResp, error) {
	return nil, nil
}

func (s *stubStore) DeleteUser(u *models.UserDB) error {
	return nil
}

func (s *stubStore) VerifyUserCredentialsSecure(user *models.UserReq) bool {
	return false
}

func TestHandleUserCreateReturnsCreatedUser(t *testing.T) {
	gin.SetMode(gin.TestMode)

	store := &stubStore{
		createUserFn: func(u *models.UserDB) error {
			u.ID = 42
			return nil
		},
	}

	router := gin.New()
	router.POST("/users", HandleUserCreate(store))

	body := []byte(`{"name":"alice","email":"alice@example.com","password":"secret"}`)
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var got models.UserResp
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if got.ID != 42 {
		t.Fatalf("id = %d, want %d", got.ID, 42)
	}
	if got.Name != "alice" {
		t.Fatalf("name = %q, want %q", got.Name, "alice")
	}
	if got.Email != "alice@example.com" {
		t.Fatalf("email = %q, want %q", got.Email, "alice@example.com")
	}
}

func TestHandleUserCreateReturnsBadRequestWhenStoreFails(t *testing.T) {
	gin.SetMode(gin.TestMode)

	store := &stubStore{
		createUserFn: func(u *models.UserDB) error {
			return errors.New("duplicate user")
		},
	}

	r := gin.New()
	r.POST("/users", HandleUserCreate(store))

	body := []byte(`{"name":"alice","email":"alice@example.com","password":"secret"}`)
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}

	var got models.AppError
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}

	if got.Error != "Cannot create user in DB: duplicate user" {
		t.Fatalf("error = %q, want %q", got.Error, "Cannot create user in DB: duplicate user")
	}
	if got.Code != http.StatusBadRequest {
		t.Fatalf("code = %d, want %d", got.Code, http.StatusBadRequest)
	}
	if got.Success {
		t.Fatal("success = true, want false")
	}
}
