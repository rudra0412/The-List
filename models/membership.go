package models

type Membership struct {
	UserID  string `gorm:"type:char(36);primary_key"`
	GroupID string `gorm:"type:char(36);primary_key"`
	Role    string
}
