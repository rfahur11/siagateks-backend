package main

import (
	"fmt"
	"log"
	"os"
	"siagateks-backend/config"
	"siagateks-backend/controllers"
	"siagateks-backend/models"
	"siagateks-backend/repositories"
	"siagateks-backend/routes"
	"siagateks-backend/services"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Overload()

	dsn := getPostgresDSN()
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

func getPostgresDSN() string {
	raw := strings.TrimSpace(os.Getenv("POSTGRES_DSN"))
	if raw != "" {
		return normalizePostgresDSN(raw)
	}

	host := getEnv("POSTGRES_HOST", "db.hkaaagsbcnqiehxccaoo.supabase.co")
	port := getEnv("POSTGRES_PORT", "5432")
	user := getEnv("POSTGRES_USER", "postgres")
	password := os.Getenv("POSTGRES_PASSWORD")
	dbname := getEnv("POSTGRES_DB", "postgres")
	sslmode := getEnv("POSTGRES_SSLMODE", "require")

	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		host,
		user,
		password,
		dbname,
		port,
		sslmode,
	)
}

func normalizePostgresDSN(raw string) string {
	if !strings.HasPrefix(raw, "postgresql://") && !strings.HasPrefix(raw, "postgres://") {
		return raw
	}

	idx := strings.Index(raw, "://")
	if idx == -1 {
		return raw
	}

	rest := raw[idx+3:]
	at := strings.LastIndex(rest, "@")
	if at == -1 {
		return raw
	}

	userInfo := rest[:at]
	hostAndPath := rest[at+1:]

	colon := strings.Index(userInfo, ":")
	if colon == -1 {
		return raw
	}

	user := userInfo[:colon]
	password := userInfo[colon+1:]

	hostPortAndDB := hostAndPath
	query := ""
	if q := strings.Index(hostAndPath, "?"); q >= 0 {
		hostPortAndDB = hostAndPath[:q]
		query = hostAndPath[q+1:]
	}

	hostPort := hostPortAndDB
	dbname := "postgres"
	if slash := strings.Index(hostPortAndDB, "/"); slash >= 0 {
		hostPort = hostPortAndDB[:slash]
		if slash+1 < len(hostPortAndDB) {
			dbname = hostPortAndDB[slash+1:]
		}
	}

	host := hostPort
	port := "5432"
	if p := strings.LastIndex(hostPort, ":"); p > 0 {
		host = hostPort[:p]
		if p+1 < len(hostPort) {
			port = hostPort[p+1:]
		}
	}

	sslmode := "require"
	for _, part := range strings.Split(query, "&") {
		if strings.HasPrefix(part, "sslmode=") {
			value := strings.TrimPrefix(part, "sslmode=")
			if value != "" {
				sslmode = value
			}
			break
		}
	}

	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		host,
		user,
		password,
		dbname,
		port,
		sslmode,
	)
}
