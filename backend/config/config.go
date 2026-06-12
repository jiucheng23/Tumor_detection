package config //这个文件是配置数据库连接的

import (
	"fmt"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"log"
	"os"
)

// DB 作为全局变量
var DB *gorm.DB

// LoadEnv 只负责加载 .env 配置

func LoadEnv() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("❌ 加载 .env 文件失败")
	}
}

// InitDB 负责连接数据库
func InitDB() {
	// 读取 .env 变量（如果 .env 没加载，需要在 main.go 先调用 config.LoadEnv()）
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASS")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	// MySQL 连接字符串
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	// 连接数据库
	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("❌ 数据库连接失败: %v", err)
	}
	fmt.Println("✅ 数据库连接成功！")
}

// GetDB 返回数据库连接
func GetDB() *gorm.DB {
	return DB
} //这是是后面如果有定时任务课返回数据库db实例
