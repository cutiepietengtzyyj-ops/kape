package models

import (
	"context"
	"errors"
	"inventory_backend/config"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID        int
	Name      string
	Email     string
	Password  string
	CreatedAt time.Time
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func Signup(user User) error {
	hashedPwd, _ := HashPassword(user.Password)
	query := `INSERT INTO users (name,email,password,created_at) VALUES ($1,$2,$3,$4)`
	_, err := config.DB.Exec(context.Background(), query, user.Name, user.Email, hashedPwd, time.Now())
	return err
}

func Login(email, password string) (*User, error) {
	var user User
	query := `SELECT id,name,email,password,created_at FROM users WHERE email=$1`
	row := config.DB.QueryRow(context.Background(), query, email)
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.Password, &user.CreatedAt)
	if err != nil {
		return nil, errors.New("user not found")
	}
	if !CheckPasswordHash(password, user.Password) {
		return nil, errors.New("invalid credentials")
	}
	return &user, nil
}
