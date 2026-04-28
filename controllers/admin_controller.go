package controllers

import (
	"net/http"
	"time"

	"rentcar-backend/config"
	"rentcar-backend/models"

	"github.com/gin-gonic/gin"
)

type DashboardStats struct {
	TotalCars        int64              `json:"total_cars"`
	AvailableCars    int64              `json:"available_cars"`
	TotalUsers       int64              `json:"total_users"`
	TotalRentals     int64              `json:"total_rentals"`
	ActiveRentals    int64              `json:"active_rentals"`
	TotalRevenue     float64            `json:"total_revenue"`
	MonthlyRevenue   []MonthlyRevenue   `json:"monthly_revenue"`
	TopRentedCars    []models.RentalStats `json:"top_rented_cars"`
	RentalStatusDist []StatusDistribution `json:"rental_status_distribution"`
}

type MonthlyRevenue struct {
	Month       string  `json:"month"`
	Year        int     `json:"year"`
	TotalRental int64   `json:"total_rental"`
	Revenue     float64 `json:"revenue"`
}

type StatusDistribution struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

func GetDashboardStats(c *gin.Context) {
	var stats DashboardStats

	config.DB.Model(&models.Car{}).Count(&stats.TotalCars)
	config.DB.Model(&models.Car{}).Where("is_available = true").Count(&stats.AvailableCars)
	config.DB.Model(&models.User{}).Where("role = 'user'").Count(&stats.TotalUsers)
	config.DB.Model(&models.Rental{}).Count(&stats.TotalRentals)
	config.DB.Model(&models.Rental{}).Where("status IN ('confirmed','ongoing')").Count(&stats.ActiveRentals)

	config.DB.Model(&models.Rental{}).
		Where("status = 'completed'").
		Select("COALESCE(SUM(total_price), 0)").
		Scan(&stats.TotalRevenue)

	now := time.Now()
	for i := 5; i >= 0; i-- {
		targetMonth := now.AddDate(0, -i, 0)
		year := targetMonth.Year()
		month := int(targetMonth.Month())

		var monthly MonthlyRevenue
		monthly.Month = targetMonth.Format("January")
		monthly.Year = year

		config.DB.Model(&models.Rental{}).
			Where("EXTRACT(YEAR FROM created_at) = ? AND EXTRACT(MONTH FROM created_at) = ? AND status = 'completed'", year, month).
			Select("COUNT(*) as total_rental, COALESCE(SUM(total_price), 0) as revenue").
			Scan(&monthly)

		monthly.Month = targetMonth.Format("January")
		monthly.Year = year

		stats.MonthlyRevenue = append(stats.MonthlyRevenue, monthly)
	}

	config.DB.Model(&models.Rental{}).
		Select("rentals.car_id, cars.name as car_name, cars.brand, COUNT(rentals.id) as total_rented, COALESCE(SUM(rentals.total_price), 0) as total_revenue").
		Joins("JOIN cars ON cars.id = rentals.car_id").
		Where("rentals.status != 'cancelled'").
		Group("rentals.car_id, cars.name, cars.brand").
		Order("total_rented DESC").
		Limit(5).
		Scan(&stats.TopRentedCars)

	statuses := []string{"pending", "confirmed", "ongoing", "completed", "cancelled"}
	for _, status := range statuses {
		var dist StatusDistribution
		dist.Status = status
		config.DB.Model(&models.Rental{}).Where("status = ?", status).Count(&dist.Count)
		stats.RentalStatusDist = append(stats.RentalStatusDist, dist)
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}

func GetTopRentedCars(c *gin.Context) {
	var topCars []models.RentalStats

	config.DB.Model(&models.Rental{}).
		Select("rentals.car_id, cars.name as car_name, cars.brand, COUNT(rentals.id) as total_rented, COALESCE(SUM(rentals.total_price), 0) as total_revenue").
		Joins("JOIN cars ON cars.id = rentals.car_id").
		Where("rentals.status != 'cancelled'").
		Group("rentals.car_id, cars.name, cars.brand").
		Order("total_rented DESC").
		Limit(10).
		Scan(&topCars)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    topCars,
	})
}

func GetAllUsers(c *gin.Context) {
	var users []models.User
	config.DB.Where("role = 'user'").Find(&users)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    users,
	})
}
