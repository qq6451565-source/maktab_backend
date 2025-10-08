package models

import "gorm.io/gorm"

type Task struct {
	gorm.Model
	Title       string `json:"title"`
	Description string `json:"description"`
	Image       string `json:"image"` // Suret: qismi
	Status      string `json:"status"`
}
