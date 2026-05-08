package main

import (
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"gin-grpc-file-service/file-web/internal/grpcclient"
	"gin-grpc-file-service/file-web/internal/handler"
	"gin-grpc-file-service/file-web/internal/service"
	"gin-grpc-file-service/file-web/internal/storage"
)

func main() {
	// 获取配置
	webPort := os.Getenv("WEB_PORT")
	if webPort == "" {
		webPort = "8080"
	}

	grpcAddr := os.Getenv("GRPC_SERVER_ADDR")
	if grpcAddr == "" {
		grpcAddr = "localhost:50051"
	}

	uploadDir := os.Getenv("UPLOAD_DIR")
	if uploadDir == "" {
		uploadDir = "uploads"
	}

	// 初始化本地存储
	localStorage := storage.NewLocalStorage(uploadDir)

	// 初始化 gRPC 客户端
	grpcClient, err := grpcclient.NewFileServiceClient(grpcAddr)
	if err != nil {
		log.Fatalf("Failed to connect to file service: %v", err)
	}
	defer grpcClient.Close()

	// 初始化 service
	fileService := service.NewFileService(localStorage, grpcClient)

	// 初始化 handler
	fileHandler := handler.NewFileHandler(fileService)

	// 设置 Gin 路由
	r := gin.Default()

	// 设置最大上传文件大小（100MB）
	r.MaxMultipartMemory = 100 << 20

	// 路由
	r.POST("/api/files/uploads", fileHandler.Uploads)
	r.GET("/api/files", fileHandler.List)
	r.GET("/api/files/download/:id", fileHandler.Download)

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	log.Printf("Web service starting on port %s", webPort)
	if err := r.Run(":" + webPort); err != nil {
		log.Fatalf("Failed to start web service: %v", err)
	}
}
