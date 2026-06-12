package main

import (
	"log"
	"tumor/config"
	"tumor/routes"
)

func main() {
	// 1. 加载 .env 配置
	config.LoadEnv()

	// 2. 初始化数据库
	config.InitDB()
	config.InitRedis()

	r := routes.SetupRouter()
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Gin 启动失败: %v", err)
	}
}
