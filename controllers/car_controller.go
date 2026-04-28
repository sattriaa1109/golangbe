package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"rentcar-backend/config"
	"rentcar-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func GetAllCars(c *gin.Context) {
	var cars []models.Car

	query := config.DB.Model(&models.Car{})

	if brand := c.Query("brand"); brand != "" {
		query = query.Where("brand ILIKE ?", "%"+brand+"%")
	}

	if available := c.Query("available"); available != "" {
		isAvailable := available == "true"
		query = query.Where("is_available = ?", isAvailable)
	}

	if minPrice := c.Query("min_price"); minPrice != "" {
		if price, err := strconv.ParseFloat(minPrice, 64); err == nil {
			query = query.Where("price_per_day >= ?", price)
		}
	}

	if maxPrice := c.Query("max_price"); maxPrice != "" {
		if price, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			query = query.Where("price_per_day <= ?", price)
		}
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	offset := (page - 1) * limit

	var total int64
	query.Count(&total)

	query.Offset(offset).Limit(limit).Find(&cars)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    cars,
		"meta": gin.H{
			"total":       total,
			"page":        page,
			"limit":       limit,
			"total_pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

func GetCarByID(c *gin.Context) {
	id := c.Param("id")

	var car models.Car
	if result := config.DB.First(&car, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Mobil tidak ditemukan.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    car,
	})
}

func CreateCar(c *gin.Context) {
	var input models.CarInput

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Data tidak valid: " + err.Error(),
		})
		return
	}

	isAvailable := true
	if input.IsAvailable != nil {
		isAvailable = *input.IsAvailable
	}

	car := models.Car{
		Name:         input.Name,
		Brand:        input.Brand,
		PricePerDay:  input.PricePerDay,
		IsAvailable:  isAvailable,
		Description:  input.Description,
		Transmission: input.Transmission,
		Seats:        input.Seats,
		Year:         input.Year,
		LicensePlate: input.LicensePlate,
	}

	if result := config.DB.Create(&car); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal menambahkan mobil.",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"message": "Mobil berhasil ditambahkan.",
		"data":    car,
	})
}

func UpdateCar(c *gin.Context) {
	id := c.Param("id")

	var car models.Car
	if result := config.DB.First(&car, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Mobil tidak ditemukan.",
		})
		return
	}

	var input models.CarInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Data tidak valid: " + err.Error(),
		})
		return
	}

	isAvailable := car.IsAvailable
	if input.IsAvailable != nil {
		isAvailable = *input.IsAvailable
	}

	updates := models.Car{
		Name:         input.Name,
		Brand:        input.Brand,
		PricePerDay:  input.PricePerDay,
		IsAvailable:  isAvailable,
		Description:  input.Description,
		Transmission: input.Transmission,
		Seats:        input.Seats,
		Year:         input.Year,
		LicensePlate: input.LicensePlate,
	}

	config.DB.Model(&car).Updates(updates)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Data mobil berhasil diperbarui.",
		"data":    car,
	})
}

func DeleteCar(c *gin.Context) {
	id := c.Param("id")

	var car models.Car
	if result := config.DB.First(&car, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Mobil tidak ditemukan.",
		})
		return
	}

	config.DB.Delete(&car)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "Mobil berhasil dihapus.",
	})
}

func UploadCarImage(c *gin.Context) {
	id := c.Param("id")

	var car models.Car
	if result := config.DB.First(&car, id); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "Mobil tidak ditemukan.",
		})
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "File gambar tidak ditemukan dalam request.",
		})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true}
	if !allowedExts[ext] {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Format file tidak didukung. Gunakan JPG, JPEG, PNG, atau WEBP.",
		})
		return
	}

	if file.Size > 5*1024*1024 {
		c.JSON(http.StatusBadRequest, gin.H{
			"success": false,
			"message": "Ukuran file terlalu besar. Maksimal 5MB.",
		})
		return
	}

	uploadPath := os.Getenv("UPLOAD_PATH")
	if uploadPath == "" {
		uploadPath = "./uploads"
	}

	carsUploadPath := filepath.Join(uploadPath, "cars")
	if err := os.MkdirAll(carsUploadPath, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal membuat direktori upload.",
		})
		return
	}

	if car.ImageURL != "" {
		oldPath := "." + car.ImageURL
		os.Remove(oldPath)
	}

	filename := fmt.Sprintf("%s_%s%s", uuid.New().String(), time.Now().Format("20060102"), ext)
	savePath := filepath.Join(carsUploadPath, filename)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"message": "Gagal menyimpan file.",
		})
		return
	}

	imageURL := "/uploads/cars/" + filename
	config.DB.Model(&car).Update("image_url", imageURL)

	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"message":   "Gambar berhasil diupload.",
		"image_url": imageURL,
	})
}
