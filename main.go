package main

import (
	"log"
	"os"
	"siagateks-backend/config"
	"siagateks-backend/controllers"
	"siagateks-backend/models"
	"siagateks-backend/repositories"
	"siagateks-backend/routes"
	"siagateks-backend/services"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

func main() {
	dsn := getEnv("POSTGRES_DSN", "postgresql://postgres:[YOUR-PASSWORD]@db.hkaaagsbcnqiehxccaoo.supabase.co:5432/postgres?sslmode=require")
	mlEndpoint := getEnv("ML_SERVICE_URL", "http://127.0.0.1:8000/api/v1/analyze")
	jwtSecret := getEnv("JWT_SECRET", "siagateks-secret-key")
	port := getEnv("APP_PORT", "3000")

	db, err := config.ConnectDatabase(dsn)
	if err != nil {
		log.Println("Gagal konek ke database, pastikan PostgreSQL menyala dan konfigurasi benar")
		log.Fatal(err)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Report{}); err != nil {
		log.Fatal("Gagal migrasi database: ", err)
	}

	reportRepo := repositories.NewReportRepository(db)
	userRepo := repositories.NewUserRepository(db)

	reportService := services.NewReportService(reportRepo, mlEndpoint)
	authService := services.NewAuthService(userRepo, jwtSecret)
	userService := services.NewUserService(userRepo)

	reportController := controllers.NewReportController(reportService, userRepo, jwtSecret)
	authController := controllers.NewAuthController(authService)
	userController := controllers.NewUserController(userService)

	app := fiber.New()
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "http://localhost:3001,http://127.0.0.1:3001,http://localhost:3000,http://127.0.0.1:3000",
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))

	app.Options("/*", func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})

	routes.SetupAPIRoutes(app, reportController, authController, userController, jwtSecret)

	log.Println("SiagaTeks Go Backend berjalan di port", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
