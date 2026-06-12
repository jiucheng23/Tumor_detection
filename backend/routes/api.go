package routes

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"time"
	"tumor/auth"
	"tumor/controllers"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // ✅ 前端地址
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true, // ✅ 启用 Cookie 或 Token 支持
		MaxAge:           12 * time.Hour,
	}))
	// 用户管理
	userGroup := r.Group("/user")
	{
		userGroup.POST("/register", controllers.Register)                    //注册
		userGroup.POST("/login", controllers.Login)                          //登录
		userGroup.POST("/forgot_password", controllers.ForgotPassword)       //忘记密码
		userGroup.POST("/send_code", controllers.SendVerificationCode)       //发送验证码
		userGroup.POST("/logout", auth.AuthMiddleware(), controllers.Logout) //登出
	}
	// 实际操作
	studyGroup := r.Group("/do")
	studyGroup.Use(auth.AuthMiddleware()) // 这里加 JWT 认证
	{
		studyGroup.POST("/create", controllers.CreatePatient)                                       //添加患者信息
		studyGroup.POST("/upload", controllers.UploadCTImageToOSS)                           //上传图片
		studyGroup.POST("/insert-ct-image-record", controllers.InsertCTImageRecords)         //插入记录上传一个患者的图片信息
		studyGroup.DELETE("/Delete", controllers.DeletePicture)                              //删除图片
		studyGroup.POST("/Update", controllers.UpdatePatient)                                //修改患者信息
		studyGroup.GET("/GetPicture", controllers.GetPicture)                                //获取所有的图像
		studyGroup.GET("/GetDoctorInfo", controllers.GetDoctorInfoWithPatientCount)          //获取医生信息和患者数量
		studyGroup.GET("/etPatientBy", controllers.GetPatientAndStatusByID)                  //获取某患者的信息
		studyGroup.GET("/GetAnalysisWith", controllers.GetAnalysisWithImagesByBody)          //点击已分析，点击查看分析记录（文字加图片）
		studyGroup.DELETE("/DeleteAnalysisRecord", controllers.DeleteAnalysisRecord)         //在分析历史记录中单个删除记录（文字加图片）
		studyGroup.GET("/etAllPatients", controllers.GetAllPatientsWithStatus)               //查询分析页面点击选择一个患者（包含name+ID+性别+是否分析）
		studyGroup.GET("/SearchPatients", controllers.SearchPatientsWithStatusAndImageCount) //通过患者编号或名字进行模糊查询
		studyGroup.GET("/GetPatientsByGender", controllers.GetPatientsByGender)              //通过性别进行查询
		studyGroup.GET("/GetPatientsBy", controllers.GetPatientsByAnalysisStatus)            //通过状态进行查询
		studyGroup.DELETE("/DeletePatientWith", controllers.DeletePatientWithJSON)           //删除患者所有信息，警惕使用，意味着清空该患者所有数据
		studyGroup.POST("/analyze", controllers.AnalyzeHandler)                              //从某患者的所有CT图中选择一张或多张图片进行分析(返回分析结果)
	}

	return r
}
