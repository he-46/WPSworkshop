package main

import (
	"fmt"
	"log"
	"net"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	pb "gin-grpc-file-service/file-service/gen/filepb"
	"gin-grpc-file-service/file-service/internal/database"
	"gin-grpc-file-service/file-service/internal/handler"
	"gin-grpc-file-service/file-service/internal/repository"
	"gin-grpc-file-service/file-service/internal/service"
)

func main() {
	// 获取配置
	port := os.Getenv("FILE_SERVICE_PORT")
	if port == "" {
		port = "50051"
	}

	dbPath := os.Getenv("FILE_SERVICE_DB_PATH")
	if dbPath == "" {
		dbPath = "data/files.db"
	}

	// 初始化数据库
	if err := database.Init(dbPath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()

	// 初始化依赖
	repo := repository.NewFileRepository()
	svc := service.NewFileService(repo)
	grpcHandler := handler.NewFileServiceServer(svc)

	// 启动 gRPC 服务
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", port))
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterFileServiceServer(s, grpcHandler)

	// 注册反射服务（方便调试）
	reflection.Register(s)

	log.Printf("File service starting on port %s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
