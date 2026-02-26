package models

import "gorm.io/gorm"

type Users struct {
	gorm.Model
	Id       int    `gorm:"primaryKey;autoIncrement"`
	Username string `gorm:"uniqueIndex; not null"`
	Password string `gorm:"not null"`
	Role     string `gorm:"default:user"`
}
