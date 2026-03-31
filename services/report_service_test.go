package services

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"siagateks-backend/models"
)

type mockReportRepo struct {
	createCalled bool
	updateCalled bool
	stored       []models.Report
}

func (m *mockReportRepo) CreateReport(report *models.Report) error {
	m.createCalled = true
	m.stored = append(m.stored, *report)
	return nil
}

func (m *mockReportRepo) UpdateReport(report *models.Report) error {
	m.updateCalled = true
	m.stored = append(m.stored, *report)
	return nil
}

func (m *mockReportRepo) GetAllReports() ([]models.Report, error) {
	return m.stored, nil
}

func (m *mockReportRepo) GetReportsByReporterContact(contact string) ([]models.Report, error) {
	filtered := make([]models.Report, 0)
	for i := range m.stored {
		if m.stored[i].ReporterContact == contact {
			filtered = append(filtered, m.stored[i])
		}
	}
	return filtered, nil
}

func (m *mockReportRepo) GetReportByID(id string) (*models.Report, error) {
	for i := range m.stored {
		if m.stored[i].ID == id {
			return &m.stored[i], nil
		}
	}

	return nil, nil
}

func (m *mockReportRepo) GetReportStats() (*models.ReportStats, error) {
	return &models.ReportStats{}, nil
}

func TestCreateAndAnalyzeReport_Success(t *testing.T) {
	mlServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(models.MLResponse{
			ReportID:   "REP-1",
			Category:   "Medis",
			Urgency:    "Kritis",
			Confidence: 0.91,
			Entities: map[string]interface{}{
				"korban_rentan":   []string{"Lansia"},
				"angka_kuantitas": []string{"3"},
			},
		})
	}))
	defer mlServer.Close()

	repo := &mockReportRepo{}
	svc := NewReportService(repo, mlServer.URL)

	report, err := svc.CreateAndAnalyzeReport(models.CreateReportRequest{
		Text:     "Ada 3 lansia butuh bantuan medis",
		Location: "Bandung",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if report == nil {
		t.Fatal("expected report, got nil")
	}
	if !repo.createCalled {
		t.Fatal("expected CreateReport to be called")
	}
	if !repo.updateCalled {
		t.Fatal("expected UpdateReport to be called")
	}
	if report.Category != "Medis" {
		t.Fatalf("expected category Medis, got %s", report.Category)
	}
	if report.Urgency != "Kritis" {
		t.Fatalf("expected urgency Kritis, got %s", report.Urgency)
	}
	if report.Confidence != 0.91 {
		t.Fatalf("expected confidence 0.91, got %f", report.Confidence)
	}
	if !strings.Contains(report.Entities, "Lansia") {
		t.Fatalf("expected entities to contain Lansia, got %s", report.Entities)
	}
}

func TestCreateAndAnalyzeReport_MLUnavailable(t *testing.T) {
	mlServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	mlURL := mlServer.URL
	mlServer.Close()

	repo := &mockReportRepo{}
	svc := NewReportService(repo, mlURL)

	report, err := svc.CreateAndAnalyzeReport(models.CreateReportRequest{
		Text:     "Terjebak banjir",
		Location: "Jakarta",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if report == nil {
		t.Fatal("expected report, got nil")
	}
	if !repo.createCalled {
		t.Fatal("expected CreateReport to be called")
	}
	if repo.updateCalled {
		t.Fatal("expected UpdateReport not to be called when ML is unavailable")
	}
	if report.Category != "Menganalisis..." {
		t.Fatalf("expected fallback category, got %s", report.Category)
	}
	if report.Entities != "{}" {
		t.Fatalf("expected fallback entities {}, got %s", report.Entities)
	}
}
