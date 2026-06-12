package models

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"mime/multipart"
	"os"
	"strings"
	"time"
	"tumor/config"
)

type CTImage struct {
	ID         int       `gorm:"primaryKey;autoIncrement" json:"id"`
	PatientID  int       `gorm:"not null" json:"patient_id"`
	ImageURL   string    `gorm:"type:varchar(500)" json:"image_url"`
	UploadTime time.Time `gorm:"column:upload_time;autoCreateTime" json:"upload_time"`
}

type AnalyzeRequest struct {
	ImageURL string `json:"image_url"`
}

func UploadFileToOSS(fileHeader *multipart.FileHeader, dirPrefix string) (string, error) {
	// 打开文件
	src, err := fileHeader.Open()
	if err != nil {
		return "", fmt.Errorf("打开文件失败: %w", err)
	}
	defer src.Close()

	endpoint := os.Getenv("OSS_ENDPOINT")
	accessKeyID := os.Getenv("OSS_ACCESS_KEY_ID")
	accessKeySecret := os.Getenv("OSS_ACCESS_KEY_SECRET")
	bucketName := os.Getenv("OSS_BUCKET_NAME")
	objectName := fmt.Sprintf("%s/%d_%s", dirPrefix, time.Now().Unix(), fileHeader.Filename)

	client, err := oss.New(endpoint, accessKeyID, accessKeySecret)
	if err != nil {
		return "", fmt.Errorf("OSS连接失败: %w", err)
	}

	bucket, err := client.Bucket(bucketName)
	if err != nil {
		return "", fmt.Errorf("获取Bucket失败: %w", err)
	}

	err = bucket.PutObject(objectName, src)
	if err != nil {
		return "", fmt.Errorf("上传失败: %w", err)
	}

	imageURL := fmt.Sprintf("https://%s.%s/%s", bucketName, strings.TrimPrefix(endpoint, "https://"), objectName)
	return imageURL, nil
}

func GetCTImagesByPatientID(patientID string) ([]CTImage, error) {
	cacheKey := "ct_images:" + patientID
	var images []CTImage

	// Step 1: 查 Redis 缓存
	cached, err := config.RDB.Get(context.Background(), cacheKey).Result()
	if err == nil && cached != "" {
		if err := json.Unmarshal([]byte(cached), &images); err == nil {
			return images, nil // 来自缓存
		}
	}

	// Step 2: 查数据库
	if err := config.DB.Where("patient_id = ?", patientID).Find(&images).Error; err != nil {
		return nil, fmt.Errorf("数据库查询失败: %w", err)
	}

	// Step 3: 写入 Redis 缓存
	if jsonData, err := json.Marshal(images); err == nil {
		config.RDB.Set(context.Background(), cacheKey, jsonData, 10*time.Minute)
	}

	return images, nil
}
