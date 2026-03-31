package routes

import (
	"siagateks-backend/controllers"
	"siagateks-backend/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupAPIRoutes(
	app *fiber.App,
	reportController *controllers.ReportController,
	authController *controllers.AuthController,
	userController *controllers.UserController,
	jwtSecret string,
) {
	api := app.Group("/api/v1")
	auth := api.Group("/auth")
	auth.Post("/register", authController.Register)
	auth.Post("/login", authController.Login)

	protected := api.Group("", middleware.RequireJWT(jwtSecret))
	protected.Get("/reports/me", reportController.GetMyReports)

	adminOnly := protected.Group("", middleware.RequireRoles("admin"))
	adminOnly.Get("/users", userController.ListUsers)
	adminOnly.Get("/users/:id", userController.GetUserByID)
	adminOnly.Post("/users", userController.CreateUser)
	adminOnly.Put("/users/:id", userController.UpdateUser)
	adminOnly.Patch("/users/:id/role", userController.UpdateUserRole)
	adminOnly.Delete("/users/:id", userController.DeleteUser)

	api.Get("/reports", reportController.GetReports)
	api.Post("/reports", reportController.CreateReport)
	api.Put("/reports/:id", reportController.UpdateReportStatus)
	api.Put("/reports/:id/status", reportController.UpdateReportStatus)
	api.Get("/reports/stats", reportController.GetReportStats)
}
