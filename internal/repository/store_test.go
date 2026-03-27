package repository

import (
	"LogSolver/internal/models"
	"os"
	"path/filepath"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
)

func newTestStore(t *testing.T) *DbStore {
	t.Helper()

	db, err := sqlx.Connect("sqlite3", ":memory:")
	if err != nil {
		t.Fatalf("connect sqlite: %v", err)
	}

	db.MustExec(schema)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Fatalf("close sqlite: %v", err)
		}
	})

	return &DbStore{db: db}
}

func TestCreateUserStoresHashedPasswordAndVerifiesCredentials(t *testing.T) {
	store := newTestStore(t)
	user := &models.UserDB{
		Name:     "alice",
		Email:    "alice@example.com",
		Password: "s3cret-password",
	}

	if err := store.CreateUser(user); err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	if user.ID == 0 {
		t.Fatal("CreateUser() did not assign an ID")
	}

	var hashedPassword string
	if err := store.db.Get(&hashedPassword, "SELECT password FROM users WHERE id = ?", user.ID); err != nil {
		t.Fatalf("query stored password: %v", err)
	}

	if hashedPassword == user.Password {
		t.Fatal("CreateUser() stored the plain-text password")
	}

	if ok := store.VerifyUserCredentialsSecure(&models.UserReq{
		Name:     user.Name,
		Password: user.Password,
	}); !ok {
		t.Fatal("VerifyUserCredentialsSecure() = false, want true for valid credentials")
	}

	if ok := store.VerifyUserCredentialsSecure(&models.UserReq{
		Name:     user.Name,
		Password: "wrong-password",
	}); ok {
		t.Fatal("VerifyUserCredentialsSecure() = true, want false for invalid credentials")
	}
}

func TestCreateUserRejectsDuplicateUser(t *testing.T) {
	store := newTestStore(t)
	user := &models.UserDB{
		Name:     "alice",
		Email:    "alice@example.com",
		Password: "s3cret-password",
	}

	if err := store.CreateUser(user); err != nil {
		t.Fatalf("initial CreateUser() error = %v", err)
	}

	duplicate := &models.UserDB{
		Name:     user.Name,
		Email:    user.Email,
		Password: "different-password",
	}

	if err := store.CreateUser(duplicate); err == nil {
		t.Fatal("CreateUser() error = nil, want duplicate-user error")
	}

	var count int
	if err := store.db.Get(&count, "SELECT COUNT(*) FROM users"); err != nil {
		t.Fatalf("count users: %v", err)
	}

	if count != 1 {
		t.Fatalf("user count = %d, want 1", count)
	}
}

func TestOpenUsesDefaultSQLiteDSN(t *testing.T) {
	t.Setenv("SQLITE_DSN", "")

	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("chdir temp dir: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(originalWD); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	store := &DbStore{}
	if err := store.Open(); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})

	dbPath := filepath.Join(tempDir, defaultSQLiteDSN)
	if _, err := os.Stat(dbPath); err != nil {
		t.Fatalf("default sqlite database not created at %q: %v", dbPath, err)
	}
}

func TestOpenUsesSQLiteDSNFromEnv(t *testing.T) {
	originalWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}

	tempDir := t.TempDir()
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("chdir temp dir: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(originalWD); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	customDB := filepath.Join(tempDir, "custom.sqlite")
	t.Setenv("SQLITE_DSN", customDB)

	store := &DbStore{}
	if err := store.Open(); err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Errorf("Close() error = %v", err)
		}
	})

	if _, err := os.Stat(customDB); err != nil {
		t.Fatalf("sqlite database not created at %q: %v", customDB, err)
	}
}

func TestStoreReadAndDeleteUserLifecycle(t *testing.T) {
	store := newTestStore(t)
	user := &models.UserDB{
		Name:     "alice",
		Email:    "alice@example.com",
		Password: "s3cret-password",
	}

	if err := store.CreateUser(user); err != nil {
		t.Fatalf("CreateUser() error = %v", err)
	}

	users, err := store.GetUsers()
	if err != nil {
		t.Fatalf("GetUsers() error = %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("GetUsers() len = %d, want 1", len(users))
	}

	gotByID, err := store.GetUserById(user.ID)
	if err != nil {
		t.Fatalf("GetUserById() error = %v", err)
	}
	if gotByID.Name != user.Name || gotByID.Email != user.Email {
		t.Fatalf("GetUserById() = %+v, want name=%q email=%q", *gotByID, user.Name, user.Email)
	}

	gotDetail, err := store.GetUserDetail(user)
	if err != nil {
		t.Fatalf("GetUserDetail() error = %v", err)
	}
	if gotDetail.ID != user.ID {
		t.Fatalf("GetUserDetail() id = %d, want %d", gotDetail.ID, user.ID)
	}

	if err := store.DeleteUser(user); err != nil {
		t.Fatalf("DeleteUser() error = %v", err)
	}

	users, err = store.GetUsers()
	if err != nil {
		t.Fatalf("GetUsers() after delete error = %v", err)
	}
	if len(users) != 0 {
		t.Fatalf("GetUsers() len after delete = %d, want 0", len(users))
	}

	if err := store.DeleteUser(user); err == nil {
		t.Fatal("DeleteUser() error = nil, want missing-user error")
	}
}
