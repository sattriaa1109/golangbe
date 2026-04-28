package models

import (
	"time"
)

type Car struct {
	ID           uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	Name         string    `json:"name" gorm:"type:varchar(100);not null"`
	Brand        string    `json:"brand" gorm:"type:varchar(100);not null"`
	PricePerDay  float64   `json:"price_per_day" gorm:"type:decimal(12,2);not null"`
	IsAvailable  bool      `json:"is_available" gorm:"default:true"`
	ImageURL     string    `json:"image_url" gorm:"type:varchar(255)"`
	Description  string    `json:"description" gorm:"type:text"`
	Transmission string    `json:"transmission" gorm:"type:varchar(20);default:'Manual'"`
	Seats        int       `json:"seats" gorm:"default:5"`
	Year         int       `json:"year"`
	LicensePlate string    `json:"license_plate" gorm:"type:varchar(20);uniqueIndex"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	Rentals []Rental `json:"rentals,omitempty" gorm:"foreignKey:CarID"`
}

type CarInput struct {
	Name         string  `json:"name" binding:"required"`
	Brand        string  `json:"brand" binding:"required"`
	PricePerDay  float64 `json:"price_per_day" binding:"required,gt=0"`
	IsAvailable  *bool   `json:"is_available"`
	Description  string  `json:"description"`
	Transmission string  `json:"transmission"`
	Seats        int     `json:"seats"`
	Year         int     `json:"year"`
	LicensePlate string  `json:"license_plate" binding:"required"`
}
