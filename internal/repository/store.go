package repository

import (
	"LogSolver/internal/config"
	"LogSolver/internal/models"
	"errors"
	"log"

	"github.com/jmoiron/sqlx"
	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
	_ "golang.org/x/crypto/bcrypt"
)

type Store interface {
	Open() error  //Ouvrir la connexion
	Close() error //Fermer la connexion
	Health() error

	GetUsers() ([]*models.UserResp, error)
	CreateUser(u *models.UserDB) error
	GetUserById(idUser int64) (*models.UserResp, error)
	DeleteUser(u *models.UserDB) error

	VerifyUserCredentialsSecure(user *models.UserReq) bool
}

type DbStore struct {
	db *sqlx.DB
}

const defaultSQLiteDSN = "logServer.db"

var schema = `
CREATE TABLE  IF NOT EXISTS users(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
`

func (store *DbStore) Open() error {
	return store.OpenWithDSN(config.SQLiteDSN(defaultSQLiteDSN))
}

func (store *DbStore) OpenWithDSN(dsn string) error {
	//verifie si la connexion n'est pas déjà ouvert
	if store.db != nil {
		return nil
	}

	//on crée une nouvelle connexion a la base de données
	db, err := sqlx.Connect("sqlite3", dsn)
	if err != nil {
		return err
	}
	log.Println("Connected to DB")
	if _, err = db.Exec(schema); err != nil {
		_ = db.Close()
		return err
	}
	store.db = db
	return nil
}

func (store *DbStore) Close() error {
	if store.db == nil {
		return nil
	}
	log.Println("Closed DB")
	return store.db.Close()
}

func (store *DbStore) Health() error {
	if store.db == nil {
		return errors.New("database not initialized")
	}
	return store.db.Ping()
}

func (store *DbStore) GetUsers() ([]*models.UserResp, error) {
	var users []*models.UserResp
	err := store.db.Select(&users, "SELECT id,name,email FROM users")
	if err != nil {
		return nil, err
	}
	return users, nil
}

func (store *DbStore) GetUserById(idUser int64) (*models.UserResp, error) {
	var user = &models.UserResp{}

	query := "SELECT id,name,email FROM users WHERE id = ?"
	err := store.db.Get(user, query, idUser)

	if err != nil {
		return nil, err
	}
	return user, nil
}

func (store *DbStore) CreateUser(u *models.UserDB) error {
	var user = &models.UserResp{}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	//verifier si l utilisateur existe déjà
	query := "SELECT id,name,email FROM users WHERE name =? AND email= ?"
	err = store.db.Get(user, query, u.Name, u.Email)
	if err == nil { //utilisateur existe déjà
		return errors.New("l' utilisateur existe déjà")
	}

	//on insère le nouveau utilisateur
	res, err := store.db.Exec("INSERT INTO users (name, email, password) VALUES (?,?,?)", u.Name, u.Email, hashedPassword)
	if err != nil {
		return err
	}
	u.ID, err = res.LastInsertId()
	if err != nil {
		return err
	}
	return nil
}

func (store *DbStore) GetUserDetail(m *models.UserDB) (*models.UserResp, error) {
	var user = &models.UserResp{}

	query := "SELECT id,name,email FROM users WHERE name=? AND email=?"
	err := store.db.Get(user, query, m.Name, m.Email)

	if err != nil {
		return nil, err
	}
	return user, nil
}

func (store *DbStore) DeleteUser(u *models.UserDB) error {
	_, err := store.GetUserDetail(u)
	if err != nil {
		return errors.New("l'utilisateur a supprimé n'existe pas en BD ou a été déjà supprimé")
	}
	_, err = store.db.Exec("DELETE FROM users WHERE name=? AND email=?", u.Name, u.Email)
	if err != nil {
		return err
	}
	return nil
}

func (store *DbStore) VerifyUserCredentialsSecure(user *models.UserReq) bool {
	var hashedPassword string
	query := "SELECT password FROM users WHERE name=?"
	err := store.db.QueryRow(query, user.Name).Scan(&hashedPassword)
	if err != nil {
		return false
	}
	// comparer le mot de passe fourni avec le hash
	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(user.Password))
	return err == nil
}
