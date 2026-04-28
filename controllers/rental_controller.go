package controllers

import (
	"math"
	"net/http"
	"time"

	"rentcar-backend/config"
	"rentcar-backend/models"

	"github.com/gin-gonic/gin"
)

func CreateRental(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var input models.RentalInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Data tidak valid: " + err.Error(),
		})
		return
	}

	var car models.Car
	if result := config.DB.First(&car, input.CarID); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Mobil tidak ditemukan.",
		})
		return
	}

	if !car.IsAvailable {
		c.JSON(http.StatusConflict, gin.H{
			"success": false,
			"message": "Mobil sedang tidak tersedia untuk disewa.",
		})
		return
	}

	layout := "2006-01-02"
	startDate, err := time.Parse(layout, input.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Format tanggal mulai tidak valid. Gunakan format YYYY-MM-DD.",
		})
		return
	}

	endDate, err := time.Parse(layout, input.EndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Format tanggal selesai tidak valid. Gunakan format YYYY-MM-DD.",
		})
		return
	}

	if !endDate.After(startDate) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Tanggal selesai harus setelah tanggal mulai.",
		})
		return
	}

	if startDate.Before(time.Now().Truncate(24 * time.Hour)) {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Tanggal mulai tidak boleh di masa lalu.",
		})
		return
	}

	duration := endDate.Sub(startDate)
	totalDays := int(math.Ceil(duration.Hours() / 24))
	totalPrice := float64(totalDays) * car.PricePerDay

	rental := models.Rental{
		UserID:     userID.(uint),
		CarID:      input.CarID,
		StartDate:  startDate,
		EndDate:    endDate,
		TotalDays:  totalDays,
		TotalPrice: totalPrice,
		Status:     "pending",
		Notes:      input.Notes,
	}

	tx := config.DB.Begin()

	if result := tx.Create(&rental); result.Error != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal membuat transaksi sewa.",
		})
		return
	}

	if result := tx.Model(&car).Update("is_available", false); result.Error != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal memperbarui status mobil.",
		})
		return
	}

	tx.Commit()

	config.DB.Preload("User").Preload("Car").First(&rental, rental.ID)

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Penyewaan berhasil dibuat.",
		"data":    rental,
	})
}

func GetMyRentals(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var rentals []models.Rental
	config.DB.Preload("Car").Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&rentals)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rentals,
	})
}

func GetRentalByID(c *gin.Context) {
	id := c.Param("id")
	userID, _ := c.Get("user_id")
	role, _ := c.Get("role")

	var rental models.Rental
	query := config.DB.Preload("User").Preload("Car").Where("id = ?", id)

	if role != "admin" {
		query = query.Where("user_id = ?", userID)
	}

	if result := query.First(&rental); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Data sewa tidak ditemukan.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rental,
	})
}

func UpdateRentalStatus(c *gin.Context) {
	id := c.Param("id")

	var rental models.Rental
	if result := config.DB.Preload("Car").First(&rental, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Data sewa tidak ditemukan.",
		})
		return
	}

	var input struct {
		Status string `json:"status" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Data tidak valid.",
		})
		return
	}

	validStatuses := map[string]bool{
		"pending":   true,
		"confirmed": true,
		"ongoing":   true,
		"completed": true,
		"cancelled": true,
	}

	if !validStatuses[input.Status] {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Status tidak valid. Pilihan: pending, confirmed, ongoing, completed, cancelled.",
		})
		return
	}

	tx := config.DB.Begin()

	tx.Model(&rental).Update("status", input.Status)

	if input.Status == "completed" || input.Status == "cancelled" {
		tx.Model(&models.Car{}).Where("id = ?", rental.CarID).Update("is_available", true)
	}

	tx.Commit()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Status sewa berhasil diperbarui.",
		"data":    rental,
	})
}

func GetAllRentals(c *gin.Context) {
	var rentals []models.Rental

	config.DB.Preload("User").Preload("Car").
		Order("created_at DESC").
		Find(&rentals)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    rentals,
	})
}
