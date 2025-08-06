package models

import (
	"gorm.io/gorm"
)

type Post struct {
	gorm.Model
	ID      uint   `json:"id" gorm:"primaryKey"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

