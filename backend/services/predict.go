package services

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"
	"tumor/config"
	"tumor/models"
)

type PredictResponse struct {
	Findings             string `json:"findings"`
	Diagnosis            string `json:"diagnosis"`
	TreatmentSuggestions string `json:"treatment_suggestions"`
	ComparisonImage      string `json:"comparison_image"`
}

func CallFastAPIPredict(imageURL string) ([]byte, error) {
	// FastAPI 的服务地址
	fastapiURL := os.Getenv("ALGORITHM_SERVICE_URL")
	if fastapiURL == "" {
		fastapiURL = "http://127.0.0.1:8000/predict"
	}

	// 构建带查询参数的 URL
	reqURL, err := url.Parse(fastapiURL)
	if err != nil {
		return nil, fmt.Errorf("解析 URL 失败: %v", err)
	}

	// 设置查询参数
	q := reqURL.Query()
	q.Set("image_url", imageURL)
	reqURL.RawQuery = q.Encode()

	// 创建 HTTP 请求
	req, err := http.NewRequest("POST", reqURL.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头（可选）
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 执行请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求 FastAPI 失败: %v", err)
	}
	defer resp.Body.Close()

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %v", err)
	}

	// 检查 HTTP 状态码
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API 返回错误状态码: %d, 响应: %s", resp.StatusCode, string(body))
	}

	return body, nil
}
func HandlePrediction(imageURL string, patientID, doctorID uint) (map[string]interface{}, error) {
	// 调用 FastAPI 拿结果
	rawResponse, err := CallFastAPIPredict(imageURL)
	if err != nil {
		return nil, err
	}

	// 解析 JSON
	var parsed struct {
		Findings             string `json:"findings"`
		Diagnosis            string `json:"diagnosis"`
		TreatmentSuggestions string `json:"treatment_suggestions"`
		ComparisonImage      string `json:"comparison_image"` // base64 字符串
	}
	if err := json.Unmarshal(rawResponse, &parsed); err != nil {
		return nil, fmt.Errorf("解析 FastAPI 响应失败: %v", err)
	}

	// 保存 analysis_records
	record := models.AnalysisRecord{
		PatientID:            patientID,
		DoctorID:             doctorID,
		AnalysisTime:         time.Now(),
		Findings:             parsed.Findings,
		Diagnosis:            parsed.Diagnosis,
		TreatmentSuggestions: parsed.TreatmentSuggestions,
	}

	if err := config.DB.Create(&record).Error; err != nil {
		return nil, fmt.Errorf("插入 analysis_records 失败: %v", err)
	}

	if err := models.CreateOrIgnorePatientStatus(config.DB, patientID); err != nil {
		log.Printf("更新 patient_status 失败: %v", err)
	}
	// 保存 base64 图为本地临时文件
	imgBytes, err := base64.StdEncoding.DecodeString(parsed.ComparisonImage)
	if err != nil {
		return nil, fmt.Errorf("base64 解码失败: %v", err)
	}

	tempImgPath := fmt.Sprintf("processed_%d.png", time.Now().UnixNano())
	if err := os.WriteFile(tempImgPath, imgBytes, 0644); err != nil {
		return nil, fmt.Errorf("写入临时图像失败: %v", err)
	}
	defer os.Remove(tempImgPath)

	// 上传到 OSS
	ossURL, err := UploadToOSS(tempImgPath)
	if err != nil {
		return nil, fmt.Errorf("OSS 上传失败: %v", err)
	}

	// 查找 image_id（从 ct_images 通过 image_url 查）
	var ctImage models.CTImage
	if err := config.DB.Where("image_url = ?", imageURL).First(&ctImage).Error; err != nil {
		return nil, fmt.Errorf("未找到对应 CT 图像: %v", err)
	}

	// 插入 analysis_images
	image := models.AnalysisImage{
		AnalysisID:     record.ID,
		ImageID:        uint(ctImage.ID),
		ProcessedImage: ossURL,
	}
	if err := config.DB.Create(&image).Error; err != nil {
		return nil, fmt.Errorf("插入 analysis_images 失败: %v", err)
	}

	// 返回数据
	return map[string]interface{}{
		"findings":              parsed.Findings,
		"diagnosis":             parsed.Diagnosis,
		"treatment_suggestions": parsed.TreatmentSuggestions,
		"processed_image_url":   ossURL,
	}, nil
}
