package services

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"siagateks-backend/models"
	"siagateks-backend/repositories"
	"time"

	"gorm.io/gorm"
)

type ReportService interface {
	CreateAndAnalyzeReport(req models.CreateReportRequest) (*models.Report, error)
	GetAllReports() ([]models.Report, error)
	GetReportsByReporterContact(contact string) ([]models.Report, error)
	UpdateReportStatus(id string, status string) (*models.Report, error)
	UpdateReportStatusWithVolunteer(id string, status string, volunteerID *string, volunteerName *string) (*models.Report, error)
	GetReportStats() (*models.ReportStats, error)
}

type reportService struct {
	repo       repositories.ReportRepository
	mlEndpoint string
}

func NewReportService(repo repositories.ReportRepository, mlEndpoint string) ReportService {
	return &reportService{repo: repo, mlEndpoint: mlEndpoint}
}

func (s *reportService) GetAllReports() ([]models.Report, error) {
	return s.repo.GetAllReports()
}

func (s *reportService) GetReportsByReporterContact(contact string) ([]models.Report, error) {
	return s.repo.GetReportsByReporterContact(contact)
}

func (s *reportService) GetReportStats() (*models.ReportStats, error) {
	return s.repo.GetReportStats()
}

func (s *reportService) UpdateReportStatus(id string, status string) (*models.Report, error) {
	return s.UpdateReportStatusWithVolunteer(id, status, nil, nil)
}

func (s *reportService) UpdateReportStatusWithVolunteer(id string, status string, volunteerID *string, volunteerName *string) (*models.Report, error) {
	report, err := s.repo.GetReportByID(id)
	if err != nil {
		return nil, err
	}

	report.Status = status
	if volunteerID != nil {
		report.VolunteerID = volunteerID
	}
	if volunteerName != nil {
		report.VolunteerName = volunteerName
	}
	report.UpdatedAt = time.Now()

	if err := s.repo.UpdateReport(report); err != nil {
		return nil, err
	}

	return report, nil
}

func (s *reportService) CreateAndAnalyzeReport(req models.CreateReportRequest) (*models.Report, error) {
	reportID := fmt.Sprintf("REP-%d", time.Now().Unix())
	now := time.Now()

	report := &models.Report{
		ID:              reportID,
		UserID:          req.UserID,
		ReporterContact: req.ReporterContact,
		Text:            req.Text,
		Location:        req.Location,
		Status:          "Menunggu",
		Category:        "Menganalisis...",
		Urgency:         "Menganalisis...",
		Entities:        "{}",
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := s.repo.CreateReport(report); err != nil {
		return nil, err
	}

	mlReq := models.MLRequest{ReportID: reportID, Text: req.Text}
	mlBody, err := json.Marshal(mlReq)
	if err != nil {
		log.Println("Gagal membuat request body ke ML:", err)
		return report, nil
	}

	resp, err := http.Post(s.mlEndpoint, "application/json", bytes.NewBuffer(mlBody))
	if err != nil {
		log.Println("ML Service (Python) tidak dapat dihubungi:", err)
		return report, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode >= http.StatusBadRequest {
		log.Println("ML Service mengembalikan status non-sukses:", resp.StatusCode)
		return report, nil
	}

	var mlRes models.MLResponse
	if err := json.NewDecoder(resp.Body).Decode(&mlRes); err != nil {
		log.Println("Gagal membaca respons dari ML:", err)
		return report, nil
	}

	entitiesJSON, err := json.Marshal(mlRes.Entities)
	if err != nil {
		log.Println("Gagal serialisasi entities dari ML:", err)
		return report, nil
	}

	report.Category = mlRes.Category
	report.Urgency = mlRes.Urgency
	report.Confidence = mlRes.Confidence
	report.Entities = string(entitiesJSON)
	report.UpdatedAt = time.Now()

	if err := s.repo.UpdateReport(report); err != nil {
		return nil, err
	}

	return report, nil
}

func IsNotFoundError(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
