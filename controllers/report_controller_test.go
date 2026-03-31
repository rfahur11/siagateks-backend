package controllers

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"siagateks-backend/models"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

type mockReportService struct {
	reports      []models.Report
	stats        *models.ReportStats
	created      *models.Report
	updated      *models.Report
	getErr       error
	statsErr     error
	createErr    error
	updateErr    error
	lastCreateIn models.CreateReportRequest
	lastUpdateID string
	lastStatus   string
}

type mockUserRepository struct {
	users  map[string]*models.User
	getErr error
}

func (m *mockUserRepository) CreateUser(user *models.User) error {
	if m.users == nil {
		m.users = make(map[string]*models.User)
	}
	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepository) GetUserByPhone(phone string) (*models.User, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	for _, u := range m.users {
		if u.Phone == phone {
			return u, nil
		}
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockUserRepository) GetUserByID(id string) (*models.User, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}
	if user, ok := m.users[id]; ok {
		return user, nil
	}
	return nil, gorm.ErrRecordNotFound
}

func (m *mockUserRepository) GetAllUsers() ([]models.User, error) {
	if m.getErr != nil {
		return nil, m.getErr
	}

	result := make([]models.User, 0, len(m.users))
	for _, u := range m.users {
		result = append(result, *u)
	}

	return result, nil
}

func (m *mockUserRepository) UpdateUser(user *models.User) error {
	if m.getErr != nil {
		return m.getErr
	}

	m.users[user.ID] = user
	return nil
}

func (m *mockUserRepository) DeleteUserByID(id string) error {
	if m.getErr != nil {
		return m.getErr
	}

	if _, ok := m.users[id]; !ok {
		return gorm.ErrRecordNotFound
	}

	delete(m.users, id)
	return nil
}

func (m *mockReportService) GetAllReports() ([]models.Report, error) {
	return m.reports, m.getErr
}

func (m *mockReportService) GetReportsByReporterContact(contact string) ([]models.Report, error) {
	return m.reports, m.getErr
}

func (m *mockReportService) CreateAndAnalyzeReport(req models.CreateReportRequest) (*models.Report, error) {
	m.lastCreateIn = req
	return m.created, m.createErr
}

func (m *mockReportService) UpdateReportStatus(id string, status string) (*models.Report, error) {
	m.lastUpdateID = id
	m.lastStatus = status
	return m.updated, m.updateErr
}

func (m *mockReportService) UpdateReportStatusWithVolunteer(id string, status string, volunteerID *string, volunteerName *string) (*models.Report, error) {
	m.lastUpdateID = id
	m.lastStatus = status
	return m.updated, m.updateErr
}

func (m *mockReportService) GetReportStats() (*models.ReportStats, error) {
	return m.stats, m.statsErr
}

func TestCreateReport_InvalidJSON(t *testing.T) {
	svc := &mockReportService{}
	userRepo := &mockUserRepository{users: make(map[string]*models.User)}
	controller := NewReportController(svc, userRepo, "test-secret")

	app := fiber.New()
	app.Post("/api/v1/reports", controller.CreateReport)

	req := httptest.NewRequest("POST", "/api/v1/reports", strings.NewReader("{invalid"))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no app error, got %v", err)
	}

	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestCreateReport_Success(t *testing.T) {
	svc := &mockReportService{
		created: &models.Report{ID: "REP-1", Category: "Medis", Urgency: "Kritis"},
	}
	userRepo := &mockUserRepository{users: make(map[string]*models.User)}
	controller := NewReportController(svc, userRepo, "test-secret")

	app := fiber.New()
	app.Post("/api/v1/reports", controller.CreateReport)

	body := `{"text":"Perlu bantuan medis","location":"Bandung","reporter_contact":"08123456789"}`
	req := httptest.NewRequest("POST", "/api/v1/reports", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no app error, got %v", err)
	}

	if resp.StatusCode != fiber.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	respBody, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(respBody), "berhasil dikirim") {
		t.Fatalf("unexpected response body: %s", string(respBody))
	}

	if svc.lastCreateIn.Text != "Perlu bantuan medis" {
		t.Fatalf("expected parsed text, got %s", svc.lastCreateIn.Text)
	}

	if svc.lastCreateIn.ReporterContact != "08123456789" {
		t.Fatalf("expected parsed reporter_contact, got %s", svc.lastCreateIn.ReporterContact)
	}
}

func TestGetReports_Success(t *testing.T) {
	svc := &mockReportService{
		reports: []models.Report{{ID: "REP-1", Category: "Medis"}},
	}
	userRepo := &mockUserRepository{users: make(map[string]*models.User)}
	controller := NewReportController(svc, userRepo, "test-secret")

	app := fiber.New()
	app.Get("/api/v1/reports", controller.GetReports)

	req := httptest.NewRequest("GET", "/api/v1/reports", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("expected no app error, got %v", err)
	}

	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var parsed map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		t.Fatalf("failed to parse response json: %v", err)
	}

	if parsed["status"] != "success" {
		t.Fatalf("expected status success, got %v", parsed["status"])
	}
}
