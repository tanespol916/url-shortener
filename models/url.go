package models

import "time"

type URL struct {
	ID         uint   `gorm:"primaryKey"`
	Code       string `gorm:"uniqueIndex"`
	Original   string
	Visits     uint
	CreatedAt  time.Time
	LastAccess time.Time
}
