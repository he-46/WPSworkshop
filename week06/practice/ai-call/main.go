package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"

	"ai-call/config"
	"ai-call/handlers"
)

func main() {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 初始化Gin引擎
	router := gin.Default()

	// 设置中间件
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// 创建处理器
	aiHandler := handlers.NewAIHandler(cfg)

	// 设置路由
	router.POST("/api/ai/call", aiHandler.HandleAICall)

	// 健康检查路由
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "ai-call",
		})
	})

	// 启动服务器
	port := ":8081"
	fmt.Printf("服务器启动在 http://localhost%s\n", port)
	fmt.Println("API端点: POST http://localhost:8081/api/ai/call")

	if err := router.Run(port); err != nil {
		log.Fatalf("启动服务器失败: %v", err)
	}
}
