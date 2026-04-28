package models

import (
	"time"
)

type Rental struct {
	ID          uint      `json:"id" gorm:"primaryKey;autoIncrement"`
	UserID      uint      `json:"user_id" gorm:"not null"`
	CarID       uint      `json:"car_id" gorm:"not null"`
	StartDate   time.Time `json:"start_date" gorm:"not null"`
	EndDate     time.Time `json:"end_date" gorm:"not null"`
	TotalDays   int       `json:"total_days" gorm:"not null"`
	TotalPrice  float64   `json:"total_price" gorm:"type:decimal(12,2);not null"`
	Status      string    `json:"status" gorm:"type:varchar(20);default:'pending'"`
	Notes       string    `json:"notes" gorm:"type:text"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Car  Car  `json:"car,omitempty" gorm:"foreignKey:CarID"`
}

type RentalInput struct {
	CarID     uint   `json:"car_id" binding:"required"`
	StartDate string `json:"start_date" binding:"required"`
	EndDate   string `json:"end_date" binding:"required"`
	Notes     string `json:"notes"`
}

type RentalStats struct {
	CarID       uint    `json:"car_id"`
	CarName     string  `json:"car_name"`
	Brand       string  `json:"brand"`
	TotalRented int64   `json:"total_rented"`
	TotalRevenue float64 `json:"total_revenue"`
}
