package models

import (
	"github.com/google/uuid"
	"time"
)

type Group struct {
	ID          string    `firestore:"id,omitempty" json:"id"`
	Name        string    `firestore:"name" json:"name"`
	Description string    `firestore:"description" json:"description"`
	CreatedBy   string    `firestore:"created_by" json:"created_by"` // userId
	CreatedAt   time.Time `firestore:"created_at" json:"created_at"`
}

func NewGroup(name, createdBy string) Group {
	return Group{
		ID:        uuid.New().String(),
		Name:      name,
		CreatedBy: createdBy,
	}
}
