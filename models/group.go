package models

import (
	"github.com/google/uuid"
)

type Group struct {
	ID        string `gorm:"type:char(36);primary_key" json:"id"`
	Name      string `json:"name"`
	CreatedBy string `json:"created_by"`
}

func NewGroup(name, createdBy string) Group {
	return Group{
		ID:        uuid.New().String(),
		Name:      name,
		CreatedBy: createdBy,
	}
}
