package routes

import (
	"net/http"
	"os"

	"rentcar-backend/controllers"
	"rentcar-backend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	uploadPath := os.Getenv("UPLOAD_PATH")
	if uploadPath == "" {
		uploadPath = "./uploads"
	}
	r.Static("/uploads", uploadPath)

	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Selamat datang di RentCar API",
			"version": "1.0.0",
			"status":  "running",
		})
	})

	api := r.Group("/api/v1")

	auth := api.Group("/auth")
	{
		auth.POST("/register", controllers.Register)
		auth.POST("/login", controllers.Login)
		auth.GET("/profile", middleware.AuthMiddleware(), controllers.GetProfile)
	}

	cars := api.Group("/cars")
	{
		cars.GET("", controllers.GetAllCars)
		cars.GET("/:id", controllers.GetCarByID)

		adminCars := cars.Group("")
		adminCars.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
		{
			adminCars.POST("", controllers.CreateCar)
			adminCars.PUT("/:id", controllers.UpdateCar)
			adminCars.DELETE("/:id", controllers.DeleteCar)
			adminCars.POST("/:id/upload-image", controllers.UploadCarImage)
		}
	}

	rentals := api.Group("/rentals")
	rentals.Use(middleware.AuthMiddleware())
	{
		rentals.POST("", controllers.CreateRental)
		rentals.GET("", controllers.GetMyRentals)
		rentals.GET("/:id", controllers.GetRentalByID)
		rentals.GET("/:id/receipt", controllers.GenerateRentalReceipt)

		adminRentals := rentals.Group("")
		adminRentals.Use(middleware.AdminMiddleware())
		{
			adminRentals.GET("/all/list", controllers.GetAllRentals)
			adminRentals.PUT("/:id/status", controllers.UpdateRentalStatus)
		}
	}

	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware(), middleware.AdminMiddleware())
	{
		admin.GET("/dashboard", controllers.GetDashboardStats)
		admin.GET("/top-cars", controllers.GetTopRentedCars)
		admin.GET("/users", controllers.GetAllUsers)
	}
}
