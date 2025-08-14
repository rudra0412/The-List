package models

import (
	"github.com/google/uuid"
	"time"
)

type User struct {
	ID        string    `firestore:"id,omitempty" json:"id"`
	Name      string    `firestore:"name" json:"name"`
	Email     string    `firestore:"email" json:"email"`
	Password  string    `firestore:"password,omitempty" json:"-"` // hashed; never return
	CreatedAt time.Time `firestore:"created_at" json:"created_at"`
}

func NewUser(name, email, hashedPassword string) User {
	return User{
		ID:       uuid.New().String(),
		Name:     name,
		Email:    email,
		Password: hashedPassword,
	}
}
