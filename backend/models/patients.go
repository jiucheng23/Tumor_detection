package models

import (
	"errors"
	"fmt"
	"tumor/config"
)

type Patients struct {
	// gorm.Model 为结构体添加了 ID、CreatedAt、UpdatedAt、DeletedAt 字段
	// 如果不想自动加上这些字段，可以将 gorm.Model 注释掉

	Id                 uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Name               string `json:"name"`
	Phone              string `json:"phone"`
	Age                int    `json:"age"`
	SuffererId         string `json:"sufferer_id"`
	Gender             string `json:"gender"`
	BirthDate          string `json:"birth_date"`
	Address            string `json:"address"`
	EmergencyContact   string `json:"emergency_contact"`
	BloodType          string `json:"blood_type"`
	AllergyHistory     string `json:"allergy_history"`
	PastMedicalHistory string `json:"past_medical_history"`
}

func Creatett(p *Patients) error {
	if err := config.DB.Create(p).Error; err != nil {
		return errors.New("数据库插入失败")
	}
	return nil
}

func CountPatients() (int64, error) {
	var count int64
	if err := config.DB.Model(&Patients{}).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

type PatientWithStatuses struct {
	Patient  Patients
	Statuses []PatientStatus
}

func GetPatientAndStatusesByID(id uint) (*PatientWithStatuses, error) {
	var patient Patients
	if err := config.DB.First(&patient, id).Error; err != nil {
		return nil, fmt.Errorf("未找到患者: %w", err)
	}

	var statuses []PatientStatus
	if err := config.DB.Where("patient_id = ?", id).Find(&statuses).Error; err != nil {
		return nil, fmt.Errorf("查询状态记录失败: %w", err)
	}

	return &PatientWithStatuses{
		Patient:  patient,
		Statuses: statuses,
	}, nil
}
