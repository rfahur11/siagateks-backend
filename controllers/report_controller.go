package controllers

import (
	"errors"
	"strings"

	"siagateks-backend/models"
	"siagateks-backend/repositories"
	"siagateks-backend/services"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type ReportController struct {
	service  services.ReportService
	userRepo repositories.UserRepository
	jwtKey   []byte
}

func NewReportController(service services.ReportService, userRepo repositories.UserRepository, jwtSecret string) *ReportController {
	return &ReportController{
		service:  service,
		userRepo: userRepo,
		jwtKey:   []byte(jwtSecret),
	}
}

func (rc *ReportController) GetReports(c *fiber.Ctx) error {
	reports, err := rc.service.GetAllReports()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Gagal mengambil data laporan",
		})
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"data":   reports,
	})
}

func (rc *ReportController) GetMyReports(c *fiber.Ctx) error {
	phone, _ := c.Locals("phone").(string)
	phone = strings.TrimSpace(phone)
	if phone == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "phone_number tidak ditemukan dalam token",
		})
	}

	reports, err := rc.service.GetReportsByReporterContact(phone)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Gagal mengambil riwayat laporan warga",
		})
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"data":   reports,
	})
}

func (rc *ReportController) CreateReport(c *fiber.Ctx) error {
	var req models.CreateReportRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Format JSON tidak valid",
		})
	}

	// ============ HYBRID LOGIC: USER (TERAUTENTIKASI) vs GUEST ============
	authHeader := c.Get("Authorization")

	if authHeader != "" {
		// Ada token - USER terautentikasi
		userID, reporterContact, err := rc.parseTokenAndGetContact(authHeader)
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
		req.UserID = userID
		req.ReporterContact = reporterContact
	} else {
		// Tidak ada token - GUEST
		// Wajibkan reporter_contact dari body
		if strings.TrimSpace(req.ReporterContact) == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "reporter_contact wajib diisi untuk guest atau sertakan Authorization header untuk user terautentikasi",
			})
		}
	}

	// Validasi text wajib ada
	if strings.TrimSpace(req.Text) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "text wajib diisi",
		})
	}

	// ============ LANJUT PROSES NORMAL ============
	report, err := rc.service.CreateAndAnalyzeReport(req)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Gagal memproses laporan darurat",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Laporan darurat berhasil dikirim dan dianalisis",
		"data":    report,
	})
}

// Helper: Parse JWT dan ambil phone number user
func (rc *ReportController) parseTokenAndGetContact(authHeader string) (*string, string, error) {
	// Format: "Bearer <token>"
	const bearerScheme = "Bearer "
	if !strings.HasPrefix(authHeader, bearerScheme) {
		return nil, "", errors.New("format Authorization header tidak valid, gunakan 'Bearer <token>'")
	}

	tokenString := authHeader[len(bearerScheme):]

	// Parse token
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		// Verifikasi signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("signing method tidak valid")
		}
		return rc.jwtKey, nil
	})

	if err != nil {
		return nil, "", errors.New("gagal parse token: " + err.Error())
	}

	if !token.Valid {
		return nil, "", errors.New("token tidak valid")
	}

	// Ekstrak user_id dari claims (sub = subject = user ID dalam JWT)
	userID, ok := claims["sub"].(string)
	if !ok || userID == "" {
		return nil, "", errors.New("user_id tidak ditemukan dalam token")
	}

	// Query ke database cari user berdasarkan ID
	user, err := rc.userRepo.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, "", errors.New("user tidak ditemukan")
		}
		return nil, "", errors.New("gagal query user: " + err.Error())
	}

	// Kembalikan user ID dan phone number sebagai reporter_contact
	return &userID, user.Phone, nil
}

func (rc *ReportController) UpdateReportStatus(c *fiber.Ctx) error {
	id := c.Params("id")

	var req models.UpdateStatusRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Format JSON tidak valid",
		})
	}

	if strings.TrimSpace(req.Status) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "status wajib diisi",
		})
	}

	authHeader := c.Get("Authorization")
	if strings.TrimSpace(authHeader) == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Authorization header wajib diisi",
		})
	}

	volunteerID, volunteerName, err := rc.parseTokenAndGetVolunteer(authHeader)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	report, err := rc.service.UpdateReportStatusWithVolunteer(id, req.Status, volunteerID, volunteerName)
	if err != nil {
		if services.IsNotFoundError(err) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"error": "Laporan tidak ditemukan",
			})
		}

		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Gagal memperbarui status laporan",
		})
	}

	return c.JSON(fiber.Map{
		"status":  "success",
		"message": "Status laporan berhasil diperbarui",
		"data":    report,
	})
}

func (rc *ReportController) parseTokenAndGetVolunteer(authHeader string) (*string, *string, error) {
	const bearerScheme = "Bearer "
	if !strings.HasPrefix(authHeader, bearerScheme) {
		return nil, nil, errors.New("format Authorization header tidak valid, gunakan 'Bearer <token>'")
	}

	tokenString := authHeader[len(bearerScheme):]

	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("signing method tidak valid")
		}
		return rc.jwtKey, nil
	})

	if err != nil {
		return nil, nil, errors.New("gagal parse token: " + err.Error())
	}

	if !token.Valid {
		return nil, nil, errors.New("token tidak valid")
	}

	userID, ok := claims["sub"].(string)
	if !ok || userID == "" {
		return nil, nil, errors.New("user_id tidak ditemukan dalam token")
	}

	user, err := rc.userRepo.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, errors.New("user tidak ditemukan")
		}
		return nil, nil, errors.New("gagal query user: " + err.Error())
	}

	name := strings.TrimSpace(user.Name)
	return &userID, &name, nil
}

func (rc *ReportController) GetReportStats(c *fiber.Ctx) error {
	stats, err := rc.service.GetReportStats()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Gagal mengambil statistik laporan",
		})
	}

	return c.JSON(fiber.Map{
		"status": "success",
		"data":   stats,
	})
}
