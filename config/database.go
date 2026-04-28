package config

import (
	"fmt"
	"log"
	"os"

	"rentcar-backend/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func ConnectDatabase() {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Jakarta",
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_NAME"),
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Fatal("Gagal terhubung ke database:", err)
	}

	log.Println("Koneksi database berhasil!")

	err = db.AutoMigrate(
		&models.User{},
		&models.Car{},
		&models.Rental{},
	)

	if err != nil {
		log.Fatal("Gagal melakukan migrasi:", err)
	}

	log.Println("Migrasi database selesai!")

	DB = db
}
