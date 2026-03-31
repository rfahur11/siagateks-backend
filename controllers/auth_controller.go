package controllers

import (
	"siagateks-backend/models"
	"siagateks-backend/services"

	"github.com/gofiber/fiber/v2"
)

type AuthController struct {
	authService services.AuthService
}

func NewAuthController(authService services.AuthService) *AuthController {
	return &AuthController{authService: authService}
}

func (ac *AuthController) Register(c *fiber.Ctx) error {
	var req models.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Format JSON tidak valid",
		})
	}

	user, err := ac.authService.Register(req)
	if err != nil {
		switch err {
		case services.ErrInvalidAuthInput:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "phone dan password wajib diisi",
			})
		case services.ErrPhoneAlreadyRegistered:
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{
				"error": "Nomor telepon sudah terdaftar",
			})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Gagal melakukan registrasi",
			})
		}
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  "success",
		"message": "Registrasi berhasil",
		"data":    user,
	})
}

func (ac *AuthController) Login(c *fiber.Ctx) error {
	var req models.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Format JSON tidak valid",
		})
	}

	authRes, err := ac.authService.Login(req)
	if err != nil {
		switch err {
		case services.ErrInvalidAuthInput:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "phone dan password wajib diisi",
			})
		case services.ErrInvalidCredentials:
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Phone atau password salah",
			})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Gagal melakukan login",
			})
		}
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"data":   authRes,
	})
}
