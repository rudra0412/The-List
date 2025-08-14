package models

import "time"

type Member struct {
	UserID   string    `firestore:"user_id" json:"user_id"`
	Role     string    `firestore:"role" json:"role"` // "admin" | "member"
	JoinedAt time.Time `firestore:"joined_at" json:"joined_at"`
}
