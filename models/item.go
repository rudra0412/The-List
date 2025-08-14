package models

import (
	"time"
)

type Item struct {
	ID            string    `gorm:"type:char(36);primaryKey" json:"id"`
	Name          string    `json:"name"`
	Quantity      int       `json:"quantity"`
	IsBought      bool      `json:"is_bought"`
	DateAdded     time.Time `json:"date_added"`
	DateOrdered   time.Time `json:"date_ordered"`
	AddedByUserID string    `json:"added_by_user_id"`
	GroupID       string    `json:"group_id"`
}
