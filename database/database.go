package database

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"maktab/models"
)

var DB *gorm.DB

func ConnectDatabase() {
	database, err := gorm.Open(sqlite.Open("tasks.db"), &gorm.Config{})
	if err != nil {
		panic("❌ Bazaga ulanishda xato")
	}

	// Avtomatik migratsiya
	database.AutoMigrate(&models.Task{})

	DB = database
}
