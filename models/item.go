package models

import (
	"time"
)

type GroceryItem struct {
	ID            string     `firestore:"id,omitempty" json:"id"`
	Name          string     `firestore:"name" json:"name"`
	Quantity      int        `firestore:"quantity" json:"quantity"`
	Unit          string     `firestore:"unit" json:"unit"`
	Status        string     `firestore:"status" json:"status"` // "pending" | "ordered" | "bought"
	DateAdded     time.Time  `firestore:"date_added" json:"date_added"`
	DateOrdered   *time.Time `firestore:"date_ordered,omitempty" json:"date_ordered,omitempty"`
	AddedByUserID string     `firestore:"added_by_userId" json:"added_by_userId"`
}
