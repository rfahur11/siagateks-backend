package controllers

import (
	"strings"

	"siagateks-backend/models"
	"siagateks-backend/services"

	"github.com/gofiber/fiber/v2"
)

type UserController struct {
	userService services.UserService
}

func NewUserController(userService services.UserService) *UserController {
	return &UserController{userService: userService}
}

func (uc *UserController) ListUsers(c *fiber.Ctx) error {
	users, err := uc.userService.ListUsers()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Gagal mengambil daftar user",
		})
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"data":   users,
	})
}

func (uc *UserController) GetUserByID(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id user wajib diisi"})
	}

	user, err := uc.userService.GetUserByID(id)
	if err != nil {
		if err == services.ErrUserNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User tidak ditemukan"})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal mengambil detail user"})
	}

	return c.JSON(fiber.Map{"status": "success", "data": user})
}

func (uc *UserController) CreateUser(c *fiber.Ctx) error {
	var req models.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	user, err := uc.userService.CreateUser(req)
	if err != nil {
		switch err {
		case services.ErrInvalidUserInput:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "phone dan password wajib diisi"})
		case services.ErrUserPhoneAlreadyExist:
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Nomor telepon sudah terdaftar"})
		case services.ErrInvalidUserRole:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Role user tidak valid. Gunakan: admin, relawan, warga"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal membuat user"})
		}
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  "success",
		"message": "User berhasil dibuat",
		"data":    user,
	})
}

func (uc *UserController) UpdateUser(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id user wajib diisi"})
	}

	var req models.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	user, err := uc.userService.UpdateUser(id, req)
	if err != nil {
		switch err {
		case services.ErrUserNotFound:
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User tidak ditemukan"})
		case services.ErrUserPhoneAlreadyExist:
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "Nomor telepon sudah terdaftar"})
		case services.ErrInvalidUserRole:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Role user tidak valid. Gunakan: admin, relawan, warga"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal memperbarui user"})
		}
	}

	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "User berhasil diperbarui",
		"data":    user,
	})
}

func (uc *UserController) UpdateUserRole(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id user wajib diisi"})
	}

	var req struct {
		Role string `json:"role"`
	}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Format JSON tidak valid"})
	}

	user, err := uc.userService.UpdateUserRole(id, req.Role)
	if err != nil {
		switch err {
		case services.ErrUserNotFound:
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User tidak ditemukan"})
		case services.ErrInvalidUserRole:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Role user tidak valid. Gunakan: admin, relawan, warga"})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal memperbarui role user"})
		}
	}

	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Role user berhasil diperbarui",
		"data":    user,
	})
}

func (uc *UserController) DeleteUser(c *fiber.Ctx) error {
	id := strings.TrimSpace(c.Params("id"))
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "id user wajib diisi"})
	}

	if err := uc.userService.DeleteUser(id); err != nil {
		if err == services.ErrUserNotFound {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "User tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Gagal menghapus user"})
	}

	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "User berhasil dihapus",
	})
}
