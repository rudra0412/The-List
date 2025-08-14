package models

import "github.com/google/uuid"

type User struct {
	ID       string `gorm:"type:char(36);primary_key" json:"id"`
	Name     string `json:"name"`
	Email    string `gorm:"unique" json:"email"`
	Password string `json:"password"`
}

func NewUser(name, email, hashedPassword string) User {
	return User{
		ID:       uuid.New().String(),
		Name:     name,
		Email:    email,
		Password: hashedPassword,
	}
}
