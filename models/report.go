package models

import "time"

type User struct {
	ID        string    `gorm:"primaryKey;type:varchar(50)" json:"id"`
	Name      string    `gorm:"type:varchar(100)" json:"name"`
	Phone     string    `gorm:"type:varchar(30);unique;not null" json:"phone"`
	Password  string    `gorm:"type:text;not null" json:"-"`
	Role      string    `gorm:"type:varchar(30);default:'warga'" json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

type Report struct {
	ID              string    `gorm:"primaryKey;type:varchar(50)" json:"id"`
	UserID          *string   `gorm:"type:varchar(50);index" json:"user_id,omitempty"`
	ReporterContact string    `gorm:"type:varchar(100);not null;default:''" json:"reporter_contact"`
	Text            string    `gorm:"type:text" json:"text"`
	Location        string    `gorm:"type:varchar(255)" json:"location"`
	Status          string    `gorm:"type:varchar(50);default:'Menunggu'" json:"status"`
	Category        string    `gorm:"type:varchar(100)" json:"category"`
	Urgency         string    `gorm:"type:varchar(50)" json:"urgency"`
	Confidence      float64   `json:"confidence"`
	Entities        string    `gorm:"type:jsonb;default:'{}'" json:"entities"`
	VolunteerID     *string   `gorm:"type:varchar(50);index" json:"volunteer_id,omitempty"`
	VolunteerName   *string   `gorm:"type:varchar(100)" json:"volunteer_name,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CreateReportRequest struct {
	UserID          *string `json:"user_id"`
	ReporterContact string  `json:"reporter_contact"`
	Text            string  `json:"text"`
	Location        string  `json:"location"`
}

type UpdateStatusRequest struct {
	Status string `json:"status"`
}

type MLRequest struct {
	ReportID string `json:"report_id"`
	Text     string `json:"text"`
}

type MLResponse struct {
	ReportID    string                 `json:"report_id"`
	Category    string                 `json:"category"`
	Urgency     string                 `json:"urgency"`
	Confidence  float64                `json:"confidence"`
	Entities    map[string]interface{} `json:"entities"`
	ProcessedAt string                 `json:"processed_at"`
}

type ReportStats struct {
	Total   int64 `json:"total"`
	Kritis  int64 `json:"kritis"`
	Selesai int64 `json:"selesai"`
}
