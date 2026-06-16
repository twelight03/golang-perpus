package config

import (
	"fmt"
	"project-golang-perpus/models"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	dsn := "root:@tcp(127.0.0.1:3306)/dbperpus?charset=utf8mb4&parseTime=True&loc=Local"

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})

	if err != nil {
		panic("Koneksi database gagal")
	}

	fmt.Println("Database Connected!")

	DB = database

	// Auto Migrate database schema
	DB.AutoMigrate(&models.BukuTamu{})
}