package repositories

import (
	"siagateks-backend/models"

	"gorm.io/gorm"
)

type ReportRepository interface {
	CreateReport(report *models.Report) error
	UpdateReport(report *models.Report) error
	GetReportByID(id string) (*models.Report, error)
	GetAllReports() ([]models.Report, error)
	GetReportsByReporterContact(contact string) ([]models.Report, error)
	GetReportStats() (*models.ReportStats, error)
}

type reportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) ReportRepository {
	return &reportRepository{db: db}
}

func (r *reportRepository) CreateReport(report *models.Report) error {
	return r.db.Create(report).Error
}

func (r *reportRepository) UpdateReport(report *models.Report) error {
	return r.db.Save(report).Error
}

func (r *reportRepository) GetReportByID(id string) (*models.Report, error) {
	var report models.Report
	err := r.db.First(&report, "id = ?", id).Error
	if err != nil {
		return nil, err
	}

	return &report, nil
}

func (r *reportRepository) GetAllReports() ([]models.Report, error) {
	var reports []models.Report
	err := r.db.Order("created_at desc").Find(&reports).Error
	return reports, err
}

func (r *reportRepository) GetReportsByReporterContact(contact string) ([]models.Report, error) {
	var reports []models.Report
	err := r.db.Where("reporter_contact = ?", contact).Order("created_at desc").Find(&reports).Error
	return reports, err
}

func (r *reportRepository) GetReportStats() (*models.ReportStats, error) {
	stats := &models.ReportStats{}

	if err := r.db.Model(&models.Report{}).Count(&stats.Total).Error; err != nil {
		return nil, err
	}

	if err := r.db.Model(&models.Report{}).
		Where("urgency = ? AND status <> ?", "Kritis", "Selesai").
		Count(&stats.Kritis).Error; err != nil {
		return nil, err
	}

	if err := r.db.Model(&models.Report{}).
		Where("status = ?", "Selesai").
		Count(&stats.Selesai).Error; err != nil {
		return nil, err
	}

	return stats, nil
}
