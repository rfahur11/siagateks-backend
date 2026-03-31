package middleware

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func RequireJWT(jwtSecret string) fiber.Handler {
	jwtKey := []byte(jwtSecret)

	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		const bearerScheme = "Bearer "
		if !strings.HasPrefix(authHeader, bearerScheme) {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Authorization header tidak valid, gunakan 'Bearer <token>'",
			})
		}

		tokenString := strings.TrimSpace(authHeader[len(bearerScheme):])
		if tokenString == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Token JWT kosong",
			})
		}

		claims := jwt.MapClaims{}
		token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("signing method tidak valid")
			}
			return jwtKey, nil
		})

		if err != nil || !token.Valid {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Token JWT tidak valid",
			})
		}

		c.Locals("jwt_claims", claims)
		if sub, ok := claims["sub"].(string); ok {
			c.Locals("user_id", strings.TrimSpace(sub))
		}
		if phone, ok := claims["phone"].(string); ok {
			c.Locals("phone", strings.TrimSpace(phone))
		}
		if role, ok := claims["role"].(string); ok {
			c.Locals("role", strings.ToLower(strings.TrimSpace(role)))
		}

		return c.Next()
	}
}

func RequireRoles(allowedRoles ...string) fiber.Handler {
	allowed := make(map[string]struct{}, len(allowedRoles))
	for _, role := range allowedRoles {
		normalized := strings.ToLower(strings.TrimSpace(role))
		if normalized != "" {
			allowed[normalized] = struct{}{}
		}
	}

	return func(c *fiber.Ctx) error {
		role, _ := c.Locals("role").(string)
		role = strings.ToLower(strings.TrimSpace(role))

		if role == "" {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Role user tidak ditemukan",
			})
		}

		if _, ok := allowed[role]; !ok {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "Akses ditolak, role tidak memiliki izin",
			})
		}

		return c.Next()
	}
}
