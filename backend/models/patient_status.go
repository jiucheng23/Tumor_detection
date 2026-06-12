package models

import (
	"gorm.io/gorm"
	"time"
	"tumor/config"
)

type PatientStatus struct {
	PatientID        uint      `gorm:"primaryKey" json:"patient_id"`
	IsAnalyzed       bool      `gorm:"default:false" json:"is_analyzed"`
	LastAnalysisTime time.Time `json:"last_analysis_time"`
}

func (PatientStatus) TableName() string {
	return "patient_status"
}

func CountPatientsByAnalyzedStatus(isAnalyzed bool) (int64, error) {
	var count int64
	err := config.DB.Model(&PatientStatus{}).Where("is_analyzed = ?", isAnalyzed).Count(&count).Error
	return count, err
}

// 插入新 patient_status（如果不存在）
func CreateOrIgnorePatientStatus(db *gorm.DB, patientID uint) error {
	var existing PatientStatus

	// 查询是否已存在该 patient_id
	err := db.First(&existing, "patient_id = ?", patientID).Error
	if err == nil {
		// 已存在，不处理
		return nil
	}

	if err != gorm.ErrRecordNotFound {
		// 查询出错（不是没找到）
		return err
	}

	// 不存在，插入新记录
	newStatus := PatientStatus{
		PatientID:        patientID,
		IsAnalyzed:       true,
		LastAnalysisTime: time.Now(),
	}

	return db.Create(&newStatus).Error
}
