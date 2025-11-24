package models

import (
	"github.com/jackc/pgx/v5/pgxpool"
)

type User struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Surname  string `json:"surname"`
	Address  string `json:"address"`
	Phone    string `json:"phone"`
	Passport string `json:"passport"`
}

type UserRepository interface {
	CreateUser(user *User) error
}

type userRepo struct {
	// database connection
	db *pgxpool.Pool
}

func NewUserRepository(database *pgxpool.Pool) UserRepository {
	return &userRepo{db: database}
}

func (r *userRepo) CreateUser(user *User) error {
	return nil
}
