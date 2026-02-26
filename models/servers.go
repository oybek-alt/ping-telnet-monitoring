package models

import "gorm.io/gorm"

type Servers struct {
	gorm.Model
	Id       int    `gorm:"primaryKey;autoIncrement"`
	Name     string `gorm:"not null"`
	Adress   string `gorm:"not null"`
	Type     string `gorm:"not null"`
	Port     int
	IsActive bool `gorm:"default:false"`
	Status   bool `gorm:"default:false"`
}
