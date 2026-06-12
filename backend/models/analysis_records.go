package models

import "time"

type AnalysisRecord struct {
	ID                   uint            `json:"id"`
	PatientID            uint            `json:"patient_id"`
	DoctorID             uint            `json:"doctor_id"`
	AnalysisTime         time.Time       `json:"analysis_time"`
	Findings             string          `json:"findings"`
	Diagnosis            string          `json:"diagnosis"`
	TreatmentSuggestions string          `json:"treatment_suggestions"`
	Images               []AnalysisImage `gorm:"foreignKey:AnalysisID" json:"images"`
}
