package repository

import (
	"time"

	"github.com/jmoiron/sqlx"
)

type User struct {
	ID           int       `db:"id" json:"id"`
	Name         string    `db:"name" json:"name"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
}

type UserRepo struct {
	db *sqlx.DB
}

func NewUserRepo(db *sqlx.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(user *User) error {
	query := `INSERT INTO users (name, email, password_hash, created_at)
	          VALUES ($1, $2, $3, NOW()) RETURNING id, created_at`
	return r.db.QueryRowx(query, user.Name, user.Email, user.PasswordHash).Scan(&user.ID, &user.CreatedAt)
}

func (r *UserRepo) GetAll() ([]User, error) {
	var users []User
	err := r.db.Select(&users, "SELECT id, name, email, created_at FROM users")
	return users, err
}

func (r *UserRepo) GetByID(id int) (*User, error) {
	var user User
	err := r.db.Get(&user, "SELECT id, name, email, created_at FROM users WHERE id=$1", id)
	return &user, err
}
