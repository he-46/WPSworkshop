package main

import (
	"log"

	"photo-album-server/database"
	"photo-album-server/handlers"
	"photo-album-server/middleware"

	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化数据库
	if err := database.InitDB(); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}

	// 设置 Gin 模式
	gin.SetMode(gin.ReleaseMode)
	r := gin.Default()

	// 设置路由组
	api := r.Group("/api/v1")
	{
		// 用户认证路由（无需鉴权）
		api.POST("/register", handlers.Register)
		api.POST("/login", handlers.Login)

		// 需要鉴权的路由组
		auth := api.Group("")
		auth.Use(middleware.AuthMiddleware())
		{
			// 相册路由
			auth.POST("/albums", handlers.CreateAlbum)
			auth.GET("/albums", handlers.GetMyAlbums)
			auth.GET("/albums/public", handlers.GetPublicAlbums)

			// 照片路由（预留）
			// auth.POST("/albums/:id/photos", handlers.UploadPhoto)
			// auth.GET("/albums/:id/photos", handlers.GetPhotos)
		}
	}

	// 启动服务器
	log.Println("Server starting on :8081")
	if err := r.Run(":8081"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
