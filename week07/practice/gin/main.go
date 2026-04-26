package main

import (
	"fmt"
	"os"

	"gin/db"
	"gin/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	// 创建 Gin 引擎
	r := gin.Default()

	// 初始化 v2 SQLite 数据库
	sqlitePath := "students.db"
	if err := db.InitSQLite(sqlitePath); err != nil {
		fmt.Printf("[ERROR] SQLite 初始化失败: %v\n", err)
		os.Exit(1)
	}
	defer db.CloseSQLite()

	// 初始化 v3/v4 MySQL + GORM 数据库
	mysqlDSN := "root:hyh050216@tcp(127.0.0.1:3306)/student_db?charset=utf8mb4&collation=utf8mb4_unicode_ci&parseTime=True&loc=Local"
	if err := db.InitGorm(mysqlDSN); err != nil {
		fmt.Printf("[WARN] MySQL 初始化失败（v3/v4 接口不可用）: %v\n", err)
		fmt.Println("[INFO] 如需使用 v3/v4 接口，请确保 MySQL 服务已启动并创建 student_db 数据库")
		fmt.Println("[INFO] 创建数据库命令: CREATE DATABASE IF NOT EXISTS student_db DEFAULT CHARSET utf8mb4;")
	}

	// 初始化 Redis 缓存（v4 版本使用）
	if err := db.InitRedis("localhost:6379", "", 0); err != nil {
		fmt.Printf("[WARN] Redis 初始化失败（v4 缓存功能不可用）: %v\n", err)
		fmt.Println("[INFO] 如需使用 v4 缓存功能，请确保 Redis 服务已启动")
	} else {
		defer db.CloseRedis()
	}

	// 设置所有版本的路由
	routes.SetupStudentRoutes(r)

	// 启动服务器（默认监听 8080 端口）
	fmt.Println("\n[INFO] 学生信息管理系统启动，监听端口: 8080")
	fmt.Println("[INFO] =========================================")
	fmt.Println("[INFO] v1 版本（内存存储）:")
	fmt.Println("[INFO]   POST   /v1/students          - 创建学生信息")
	fmt.Println("[INFO]   GET    /v1/students          - 获取所有学生信息")
	fmt.Println("[INFO]   GET    /v1/students/:id      - 获取单个学生信息")
	fmt.Println("[INFO]   PUT    /v1/students/:id      - 更新学生信息")
	fmt.Println("[INFO]   DELETE /v1/students/:id      - 删除学生信息")
	fmt.Println("[INFO] -----------------------------------------")
	fmt.Println("[INFO] v2 版本（SQLite + 原始 SQL）:")
	fmt.Println("[INFO]   POST   /v2/students          - 创建学生信息")
	fmt.Println("[INFO]   GET    /v2/students          - 获取所有学生信息")
	fmt.Println("[INFO]   GET    /v2/students/:id      - 获取单个学生信息")
	fmt.Println("[INFO]   PUT    /v2/students/:id      - 更新学生信息")
	fmt.Println("[INFO]   DELETE /v2/students/:id      - 删除学生信息")
	fmt.Println("[INFO] -----------------------------------------")
	fmt.Println("[INFO] v3 版本（MySQL + GORM）:")
	fmt.Println("[INFO]   POST   /v3/students          - 创建学生信息")
	fmt.Println("[INFO]   GET    /v3/students          - 获取所有学生信息")
	fmt.Println("[INFO]   GET    /v3/students/:id      - 获取单个学生信息")
	fmt.Println("[INFO]   PUT    /v3/students/:id      - 更新学生信息")
	fmt.Println("[INFO]   DELETE /v3/students/:id      - 删除学生信息")
	fmt.Println("[INFO] -----------------------------------------")
	fmt.Println("[INFO] v4 版本（MySQL + GORM + Redis 缓存）:")
	fmt.Println("[INFO]   POST   /v4/students          - 创建学生信息（清除缓存）")
	fmt.Println("[INFO]   GET    /v4/students          - 获取所有学生信息（缓存 5 分钟）")
	fmt.Println("[INFO]   GET    /v4/students/:id      - 获取单个学生信息（缓存 5 分钟）")
	fmt.Println("[INFO]   PUT    /v4/students/:id      - 更新学生信息（清除缓存）")
	fmt.Println("[INFO]   DELETE /v4/students/:id      - 删除学生信息（清除缓存）")
	fmt.Println("[INFO] =========================================")

	if err := r.Run(":8080"); err != nil {
		fmt.Printf("[ERROR] 服务器启动失败: %v\n", err)
	}
}
