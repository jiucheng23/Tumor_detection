package models

type AnalysisImage struct {
	AnalysisID     uint    `json:"analysis_id"`
	ImageID        uint    `json:"image_id"`
	ProcessedImage string  `json:"processed_image"` // 处理图片
	CTImage        CTImage `json:"ct_image" gorm:"foreignKey:ImageID;references:ID"`
}

//PartitionImage string  `json:"partition_image"` //分割图片
