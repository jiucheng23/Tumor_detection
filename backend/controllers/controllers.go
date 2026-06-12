package controllers

import (
	"context"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v4"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
	"tumor/auth"
	"tumor/config"
	"tumor/models"
	"tumor/services"
)

var verificationCodes = make(map[string]string) // 存储邮箱验证码//make 是 Go 语言中的一个内建函数，用来创建并初始化切片（slice）、映射（map）和通道（channel）。
var lock = sync.Mutex{}                         //直接定义的变量               //如高频修改共享变量

// 发送验证码（注册/忘记密码）
func SendVerificationCode(c *gin.Context) {
	var request struct {
		Email string `json:"email"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请输入正确的邮箱", "code": 100})
		return
	}

	code := services.GenerateVerificationCode()

	// 写入 Redis，设置过期时间 5 分钟
	err := config.RDB.Set(config.Ctx, request.Email, code, 5*time.Minute).Err()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "验证码缓存失败", "code": 100})
		return
	}

	subject := "肿瘤医疗检测系统 - 验证码"
	body := fmt.Sprintf("您的验证码是：<b>%s</b>，5分钟内有效，请尽快进行验证", code)

	if err := services.SendEmail(request.Email, subject, body); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "邮件发送失败", "code": 100})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "验证码已发送", "code": 200})
}

// 注册用户
func Register(c *gin.Context) {
	var request struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Username string `json:"username"`
		Password string `json:"password"`
		Code     string `json:"code"`
		Phone    string `json:"phone"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误", "code": 100})
		return
	}

	// 检查用户名是否已存在
	var existing models.Doctors
	if err := config.DB.Where("username = ?", request.Username).First(&existing).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名已存在", "code": 100})
		return
	}

	// 从 Redis 获取验证码
	storedCode, err := config.RDB.Get(config.Ctx, request.Email).Result()

	if errors.Is(err, redis.Nil) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "验证码无效或已过期", "code": 100})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取验证码失败", "code": 100})
		return
	}

	if storedCode != request.Code {
		c.JSON(http.StatusBadRequest, gin.H{"error": "验证码错误", "code": 100})
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)

	user := models.Doctors{
		Name:     request.Name,
		Email:    request.Email,
		Username: request.Username,
		Password: string(hashedPassword),
		Phone:    request.Phone,
	}

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "注册失败", "code": 100})
		return
	}

	// 删除验证码
	config.RDB.Del(config.Ctx, request.Email)

	c.JSON(http.StatusOK, gin.H{"message": "注册成功", "code": 200})
}

// 登录
func Login(c *gin.Context) {
	var request struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": "参数错误"})
		return
	}

	var user models.Doctors
	if err := config.DB.Where("username = ?", request.Username).First(&user).Error; err != nil {
		c.JSON(401, gin.H{"error": "用户不存在"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(request.Password)); err != nil {
		c.JSON(401, gin.H{"error": "密码错误"})
		return
	}

	token, err := auth.GenerateToken(user.Id, user.Username)
	if err != nil {
		c.JSON(500, gin.H{"error": "生成 Token 失败"})
		return
	}
	// 获取之前的 token 键名
	oldTokenKey := fmt.Sprintf("user_token:%d", user.Id) //这里后面还是需要再看一下，因为旧token还是可以用
	// 将旧 token 添加到黑名单
	blacklistKey := fmt.Sprintf("blacklist_token:%d", user.Id)
	config.RDB.Set(context.Background(), blacklistKey, oldTokenKey, 2*time.Hour)
	// 存入 Redis
	key := fmt.Sprintf("user_token:%d", user.Id)
	err = config.RDB.Set(context.Background(), key, token, 2*time.Hour).Err()
	if err != nil {
		c.JSON(500, gin.H{"error": "Redis 存储失败"})
		return
	}

	c.JSON(200, gin.H{"message": "登录成功", "token": token})
}
func Logout(c *gin.Context) {
	authHeader := c.GetHeader("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		c.JSON(401, gin.H{"error": "未提供 Token"})
		return
	}
	tokenStr := strings.TrimPrefix(authHeader, "Bearer ")

	// 解析 token 获取 claims 和过期时间
	token, err := jwt.ParseWithClaims(tokenStr, &auth.Claims{}, func(token *jwt.Token) (interface{}, error) {
		return auth.JwtSecret, nil
	})
	if err != nil {
		c.JSON(401, gin.H{"error": "Token 无效"})
		return
	}

	claims, ok := token.Claims.(*auth.Claims)
	if !ok || !token.Valid {
		c.JSON(401, gin.H{"error": "Token 无效"})
		return
	}

	// 计算过期时间
	expiration := time.Until(claims.ExpiresAt.Time)

	// 设置 Redis 黑名单
	err = config.RDB.Set(context.Background(), "blacklist:"+tokenStr, "true", expiration).Err()
	if err != nil {
		c.JSON(500, gin.H{"error": "登出失败"})
		return
	}

	c.JSON(200, gin.H{"message": "登出成功"})
}

// 忘记密码（修改密码）
func ForgotPassword(c *gin.Context) {
	var request struct {
		Username        string `json:"username"`
		Email           string `json:"email"`
		NewPassword     string `json:"new_password"`
		ConfirmPassword string `json:"confirm_password"`
		Code            string `json:"code"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误", "code": 100})
		return
	}

	// 1. 验证账号和邮箱是否匹配
	var user models.Doctors
	if err := config.DB.Where("username = ? AND email = ?", request.Username, request.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "账号或邮箱不匹配", "code": 100})
		return
	}

	// 2. 从 Redis 读取验证码
	storedCode, err := config.RDB.Get(config.Ctx, request.Email).Result()
	if err == redis.Nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "验证码不存在或已过期", "code": 100})
		return
	} else if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "验证码验证失败", "code": 100})
		return
	}

	if storedCode != request.Code {
		c.JSON(http.StatusBadRequest, gin.H{"error": "验证码错误", "code": 100})
		return
	}

	// 3. 检查新密码是否一致
	if request.NewPassword != request.ConfirmPassword {
		c.JSON(http.StatusBadRequest, gin.H{"error": "两次输入的密码不一致", "code": 100})
		return
	}

	// 4. 加密并更新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码加密失败", "code": 100})
		return
	}

	if err := config.DB.Model(&models.Doctors{}).
		Where("username = ? AND email = ?", request.Username, request.Email).
		Update("password", string(hashedPassword)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "密码更新失败", "code": 100})
		return
	}

	// 5. 删除验证码
	config.RDB.Del(config.Ctx, request.Email)

	c.JSON(http.StatusOK, gin.H{"message": "密码修改成功", "code": 200})
}

func CreatePatient(c *gin.Context) {
	var request struct {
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

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误", "code": 100})
		return
	}

	patient := models.Patients{
		Name:               request.Name,
		Phone:              request.Phone,
		Age:                request.Age,
		SuffererId:         request.SuffererId,
		Gender:             request.Gender,
		BirthDate:          request.BirthDate,
		Address:            request.Address,
		EmergencyContact:   request.EmergencyContact,
		BloodType:          request.BloodType,
		AllergyHistory:     request.AllergyHistory,
		PastMedicalHistory: request.PastMedicalHistory,

		// IsAnalyzed 会默认使用 false（由 GORM default 支持）
	}

	if err := models.Creatett(&patient); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "添加失败", "code": 100})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "添加成功", "code": 200})
}

func UploadCTImageToOSS(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(400, gin.H{"error": "文件上传失败", "details": err.Error()})
		return
	}
	imageURL, err := models.UploadFileToOSS(file, "ct_images")
	if err != nil {
		c.JSON(500, gin.H{"error": "上传失败", "details": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "上传成功", "image_url": imageURL})
}

func InsertCTImageRecords(c *gin.Context) {
	var request struct {
		PatientID int      `json:"patient_id"` // 改为 int，与你数据库匹配
		ImageURLs []string `json:"image_urls"` // 接收多个图片URL
	}

	// 解析请求数据
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": "请求参数错误", "details": err.Error()})
		return
	}

	// 参数校验
	if request.PatientID == 0 || len(request.ImageURLs) == 0 {
		c.JSON(400, gin.H{"error": "患者ID或图片列表为空"})
		return
	}

	var records []models.CTImage
	for _, url := range request.ImageURLs {
		// 检查是否重复插入
		var count int64
		config.DB.Model(&models.CTImage{}).Where("image_url = ?", url).Count(&count)
		if count > 0 {
			continue // 跳过已存在的图片
		}

		records = append(records, models.CTImage{
			PatientID:  request.PatientID,
			ImageURL:   url,
			UploadTime: time.Now(),
		})
	}

	if len(records) == 0 {
		c.JSON(200, gin.H{"message": "没有新记录需要插入"})
		return
	}

	if err := config.DB.Create(&records).Error; err != nil {
		c.JSON(500, gin.H{"error": "保存数据库失败", "details": err.Error()})
		return
	}

	c.JSON(200, gin.H{"message": "记录插入成功", "count": len(records)})
}

func DeletePicture(c *gin.Context) { //删除患者的CT图，对应删除
	var request struct {
		ID uint `json:"id" binding:"required"`
	}
	// 解析 JSON 数据
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(400, gin.H{"error": "请求参数错误"})
		return
	}
	var image models.CTImage
	// 先查找记录是否存在
	if err := config.DB.First(&image, request.ID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "图片记录未找到", "details": err.Error()})
		return
	}

	// 执行删除
	if err := config.DB.Delete(&image).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "图片删除成功"})
}

func UpdatePatient(c *gin.Context) {
	var request struct {
		ID                 uint   `json:"id" binding:"required"` // 修改时必须传 ID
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

	// 解析 JSON 请求体
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误", "code": 100})
		return
	}

	var patient models.Patients
	if err := config.DB.First(&patient, request.ID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "未找到该患者", "code": 100})
		return
	}

	// 更新字段（按需）
	patient.Name = request.Name
	patient.Phone = request.Phone
	patient.Age = request.Age
	patient.SuffererId = request.SuffererId
	patient.Gender = request.Gender
	patient.BirthDate = request.BirthDate
	patient.Address = request.Address
	patient.EmergencyContact = request.EmergencyContact
	patient.BloodType = request.BloodType
	patient.AllergyHistory = request.AllergyHistory
	patient.PastMedicalHistory = request.PastMedicalHistory

	if err := config.DB.Save(&patient).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败", "code": 100})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "更新成功", "code": 200})
}

func GetPicture(c *gin.Context) {
	var request struct {
		PatientID string `json:"patient_id"`
	}

	if err := c.ShouldBindJSON(&request); err != nil || request.PatientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少或格式错误的 patient_id 参数"})
		return
	}

	images, err := models.GetCTImagesByPatientID(request.PatientID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败", "details": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询成功",
		"data":    images,
	})
}

func GetDoctorInfoWithPatientCount(c *gin.Context) {
	userIDRaw, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "未授权，token 无效或缺失"})
		return
	}

	userID, ok := userIDRaw.(uint)
	if !ok {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "user_id 类型错误"})
		return
	}

	doctor, err := models.GetDoctorByID(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "医生信息查询失败", "details": err.Error()})
		return
	}

	// 所有患者总数
	patientCount, err := models.CountPatients()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "患者总数查询失败", "details": err.Error()})
		return
	}

	// 已分析的数量（patient_status 中 is_analyzed = true）
	analyzedCount, err := models.CountPatientsByAnalyzedStatus(true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "已分析数量查询失败", "details": err.Error()})
		return
	}

	// 未分析的数量 = 总患者数 - 已分析
	unanalyzedCount := patientCount - analyzedCount

	c.JSON(http.StatusOK, gin.H{
		"message":          "查询成功",
		"doctor_info":      doctor,
		"patient_count":    patientCount,
		"analyzed_count":   analyzedCount,
		"unanalyzed_count": unanalyzedCount,
		"code":             200,
	})
}

func GetPatientAndStatusByID(c *gin.Context) {
	var request struct {
		ID uint `json:"id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误", "code": 100})
		return
	}

	result, err := models.GetPatientAndStatusesByID(request.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败", "details": err.Error(), "code": 100})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":        "查询成功",
		"code":           200,
		"patient_info":   result.Patient,
		"status_records": result.Statuses,
	})
}

func GetAnalysisWithImagesByBody(c *gin.Context) {

	var request struct {
		PatientID uint `json:"patient_id" binding:"required"`
	}

	// 从 JSON 请求体中绑定 patient_id
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少或错误的 patient_id 参数", "code": 100})
		return
	}

	var records []models.AnalysisRecord
	err := config.DB.
		Where("patient_id = ?", request.PatientID).
		Preload("Images").
		Preload("Images.CTImage").
		Find(&records).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "查询失败",
			"details": err.Error(),
			"code":    100,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "查询成功",
		"data":    records,
		"code":    200,
	})
}

func DeleteAnalysisRecord(c *gin.Context) {
	var request struct {
		ID uint `json:"id" binding:"required"` // analysis_records.id
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数错误", "code": 100})
		return
	}

	// 先查出这条记录的 patient_id
	var record models.AnalysisRecord
	if err := config.DB.First(&record, request.ID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "分析记录未找到", "code": 100})
		return
	}
	patientID := record.PatientID

	// 1. 删除 analysis_images 中关联记录
	if err := config.DB.Where("analysis_id = ?", request.ID).Delete(&models.AnalysisImage{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除图像关联失败", "details": err.Error(), "code": 100})
		return
	}

	// 2. 删除 analysis_records 表中记录
	if err := config.DB.Delete(&models.AnalysisRecord{}, request.ID).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除分析记录失败", "details": err.Error(), "code": 100})
		return
	}

	// 3. 检查该患者是否还有其他分析记录
	var count int64
	config.DB.Model(&models.AnalysisRecord{}).Where("patient3_id = ?", patientID).Count(&count)

	if count == 0 {
		// 没有其他分析记录，更新或删除 patient_status 表
		if err := config.DB.Where("patient_id = ?", patientID).Delete(&models.PatientStatus{}).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "更新患者分析状态失败", "details": err.Error(), "code": 100})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功", "code": 200})
}

func GetAllPatientsWithStatus(c *gin.Context) {
	type Result struct {
		ID         uint   `json:"id"`
		SuffererID string `json:"sufferer_id"`
		Name       string `json:"name"`
		Gender     string `json:"gender"`
		IsAnalyzed bool   `json:"is_analyzed"`
		ImageCount int    `json:"image_count"` //数量
	}

	type PaginatedResponse struct {
		Total      int64    `json:"total"`       // 总记录数
		TotalPages int      `json:"total_pages"` // 总页数
		Page       int      `json:"page"`        // 当前页
		PageSize   int      `json:"page_size"`   // 每页数量
		Data       []Result `json:"data"`        // 实际数据

	}
	type FullResponse struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		PaginatedResponse
	}

	var results []Result

	// 默认分页参数
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")

	// 转换为 int
	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)

	if page < 1 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 10
	}

	// 获取总条数
	var total int64
	config.DB.Table("patients").Count(&total)

	// 查询实际数据
	err := config.DB.Table("patients").
		Select(`patients.id, patients.sufferer_id, patients.name, patients.gender,
		        COALESCE(patient_status.is_analyzed, false) AS is_analyzed,
		        COUNT(ct_images.id) AS image_count`).
		Joins("LEFT JOIN patient_status ON patients.id = patient_status.patient_id").
		Joins("LEFT JOIN ct_images ON patients.id = ct_images.patient_id").
		Group("patients.id, patient_status.is_analyzed, patients.sufferer_id, patients.name, patients.gender").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Scan(&results).Error

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败", "details": err.Error(), "code": 100})
		return
	}

	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize)) // 向上取整

	c.JSON(http.StatusOK, FullResponse{
		Code:    200,
		Message: "查询成功",
		PaginatedResponse: PaginatedResponse{
			Total:      total,
			TotalPages: totalPages,
			Page:       page,
			PageSize:   pageSize,
			Data:       results,
		},
	})
}

func SearchPatientsWithStatusAndImageCount(c *gin.Context) {

	type Result struct {
		ID         uint   `json:"id"`
		SuffererID string `json:"sufferer_id"`
		Name       string `json:"name"`
		Gender     string `json:"gender"`
		IsAnalyzed bool   `json:"is_analyzed"`
		ImageCount int    `json:"image_count"` //数量
	}

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")
	suffererID := c.Query("sufferer_id")
	name := c.Query("name")

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)
	offset := (page - 1) * pageSize

	// 构建查询条件
	query := config.DB.Table("patients").
		Select(`
			patients.id,
			patients.sufferer_id,
			patients.name,
			patients.gender,
			IFNULL(patient_status.is_analyzed, false) AS is_analyzed,
			COUNT(ct_images.id) AS image_count
		`).
		Joins("LEFT JOIN patient_status ON patients.id = patient_status.patient_id").
		Joins("LEFT JOIN ct_images ON patients.id = ct_images.patient_id").
		Group("patients.id, patient_status.is_analyzed")

	if suffererID != "" {
		query = query.Where("patients.sufferer_id LIKE ?", "%"+suffererID+"%")
	}
	if name != "" {
		query = query.Where("patients.name LIKE ?", "%"+name+"%")
	}

	// 获取总数
	var total int64
	countQuery := config.DB.Model(&models.Patients{})
	if suffererID != "" {
		countQuery = countQuery.Where("sufferer_id LIKE ?", "%"+suffererID+"%")
	}
	if name != "" {
		countQuery = countQuery.Where("name LIKE ?", "%"+name+"%")
	}
	countQuery.Count(&total)

	// 分页查询
	var results []Result
	query.Limit(pageSize).Offset(offset).Scan(&results)

	c.JSON(http.StatusOK, gin.H{
		"code":        200,
		"message":     "查询成功",
		"total":       total,
		"total_pages": int(math.Ceil(float64(total) / float64(pageSize))),
		"page":        page,
		"page_size":   pageSize,
		"data":        results,
	})
}
func GetPatientsByGender(c *gin.Context) {

	type Result struct {
		ID         uint   `json:"id"`
		SuffererID string `json:"sufferer_id"`
		Name       string `json:"name"`
		Gender     string `json:"gender"`
		IsAnalyzed bool   `json:"is_analyzed"`
		ImageCount int    `json:"image_count"` //数量
	}

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")
	gender := c.Query("gender") // 直接传 "男" 或 "女"

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)
	offset := (page - 1) * pageSize

	// 构建基础查询
	query := config.DB.Table("patients").
		Select(`
			patients.id,
			patients.sufferer_id,
			patients.name,
			patients.gender,
			IFNULL(patient_status.is_analyzed, false) AS is_analyzed,
			COUNT(ct_images.id) AS image_count
		`).
		Joins("LEFT JOIN patient_status ON patients.id = patient_status.patient_id").
		Joins("LEFT JOIN ct_images ON patients.id = ct_images.patient_id").
		Group("patients.id, patient_status.is_analyzed")

	if gender != "" {
		query = query.Where("patients.gender = ?", gender)
	}

	// 总数
	var total int64
	countQuery := config.DB.Model(&models.Patients{})
	if gender != "" {
		countQuery = countQuery.Where("gender = ?", gender)
	}
	countQuery.Count(&total)

	// 查询数据
	var results []Result
	query.Limit(pageSize).Offset(offset).Scan(&results)

	c.JSON(http.StatusOK, gin.H{
		"code":        200,
		"message":     "查询成功",
		"total":       total,
		"total_pages": int(math.Ceil(float64(total) / float64(pageSize))),
		"page":        page,
		"page_size":   pageSize,
		"data":        results,
	})
}

func GetPatientsByAnalysisStatus(c *gin.Context) {

	type Result struct {
		ID         uint   `json:"id"`
		SuffererID string `json:"sufferer_id"`
		Name       string `json:"name"`
		Gender     string `json:"gender"`
		IsAnalyzed bool   `json:"is_analyzed"`
		ImageCount int    `json:"image_count"` //数量
	}

	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")
	statusStr := c.Query("is_analyzed") // "true" or "false"

	page, _ := strconv.Atoi(pageStr)
	pageSize, _ := strconv.Atoi(pageSizeStr)
	offset := (page - 1) * pageSize

	// 转换查询参数为布尔值
	isAnalyzed, err := strconv.ParseBool(statusStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 100, "error": "参数 is_analyzed 错误"})
		return
	}

	// 总数
	var total int64
	config.DB.
		Table("patients").
		Joins("LEFT JOIN patient_status ON patients.id = patient_status.patient_id").
		Where("patient_status.is_analyzed = ?", isAnalyzed).
		Count(&total)

	// 查询数据
	var results []Result
	config.DB.
		Table("patients").
		Select(`
			patients.id,
			patients.sufferer_id,
			patients.name,
			patients.gender,
			IFNULL(patient_status.is_analyzed, false) AS is_analyzed,
			COUNT(ct_images.id) AS image_count
		`).
		Joins("LEFT JOIN patient_status ON patients.id = patient_status.patient_id").
		Joins("LEFT JOIN ct_images ON patients.id = ct_images.patient_id").
		Where("patient_status.is_analyzed = ?", isAnalyzed).
		Group("patients.id, patient_status.is_analyzed").
		Limit(pageSize).
		Offset(offset).
		Scan(&results)

	// 响应
	c.JSON(http.StatusOK, gin.H{
		"code":        200,
		"message":     "查询成功",
		"total":       total,
		"total_pages": int(math.Ceil(float64(total) / float64(pageSize))),
		"page":        page,
		"page_size":   pageSize,
		"data":        results,
	})
}

// 删除患者的所有的信息，包括信息+图片+分析记录历史
func DeletePatientWithJSON(c *gin.Context) {
	var request struct {
		ID uint `json:"id" binding:"required"`
	}

	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 100, "error": "缺少或无效的 ID"})
		return
	}

	tx := config.DB.Begin()

	// 查询所有分析记录ID
	var analysisIDs []uint
	if err := tx.Model(&models.AnalysisRecord{}).
		Where("patient_id = ?", request.ID).
		Pluck("id", &analysisIDs).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"code": 100, "error": "查询分析记录失败"})
		return
	}

	// 删除 analysis_images 中的关联记录
	if len(analysisIDs) > 0 {
		if err := tx.Where("analysis_id IN ?", analysisIDs).Delete(&models.AnalysisImage{}).Error; err != nil {
			tx.Rollback()
			c.JSON(http.StatusInternalServerError, gin.H{"code": 100, "error": "删除分析图片关联失败"})
			return
		}
	}

	// 删除 ct_images 中的记录
	if err := tx.Where("patient_id = ?", request.ID).Delete(&models.CTImage{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"code": 100, "error": "删除CT图像失败"})
		return
	}

	// 删除 patient_status 中的记录
	if err := tx.Where("patient_id = ?", request.ID).Delete(&models.PatientStatus{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"code": 100, "error": "删除状态记录失败"})
		return
	}

	// 删除 analysis_records 中的记录
	if err := tx.Where("patient_id = ?", request.ID).Delete(&models.AnalysisRecord{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"code": 100, "error": "删除分析记录失败"})
		return
	}

	// 删除 patients 表中记录
	if err := tx.Where("id = ?", request.ID).Delete(&models.Patients{}).Error; err != nil {
		tx.Rollback()
		c.JSON(http.StatusInternalServerError, gin.H{"code": 100, "error": "删除患者信息失败"})
		return
	}

	tx.Commit()
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

func AnalyzeHandler(c *gin.Context) {
	imageURL := c.Query("image_url")
	patientIDStr := c.Query("patient_id")

	if imageURL == "" || patientIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少参数 image_url 或 patient_id"})
		return
	}

	patientID, err := strconv.Atoi(patientIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "patient_id 必须是数字"})
		return
	}

	// 从上下文中获取 doctor_id
	doctorIDRaw, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "无法获取用户身份信息"})
		return
	}
	doctorID := doctorIDRaw.(uint)

	// 调用服务层逻辑
	result, err := services.HandlePrediction(imageURL, uint(patientID), doctorID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "分析成功", "data": result})
}

//最后一个接口连接大模型
//大模型基本思路就是先查询到这些图片后，将这个图片选择后然后直接传入大模型
//大模型返回数据后先插入数据，然后再添加图片选择历史记录，如果没有分析过的话，就是添加一条这个患者已经分析的记录了
//难点就是如何和大模型对接了，图片应该怎么发送过去，可能涉及到转换，传入
//后续如果真的可以实现那个功能可以添加一个功能将那个处理过的图片上传OSS后再存入，并查询
//将很多的查询增加修改代码写在model层去
