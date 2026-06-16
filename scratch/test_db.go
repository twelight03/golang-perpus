package main

import (
	"fmt"
	"project-golang-perpus/config"
	"project-golang-perpus/models"
)

func main() {
	config.ConnectDB()
	var total int64
	err := config.DB.Model(&models.Siswa{}).Count(&total).Error
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Total siswa count in GORM:", total)
}
