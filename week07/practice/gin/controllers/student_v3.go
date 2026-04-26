package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"gin/models"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 全局 GORM 数据库连接
var gormDB *gorm.DB

// InitGormDB 初始化 MySQL + GORM 数据库连接
// dsn 格式: user:password@tcp(host:port)/dbname?charset=utf8mb4&parseTime=True&loc=Local
func InitGormDB(dsn string) error {
	var err error
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		gormDB = nil
		return fmt.Errorf("连接 MySQL 数据库失败: %v", err)
	}

	// 自动迁移（创建表）
	if err := db.AutoMigrate(&models.StudentV3{}); err != nil {
		gormDB = nil
		return fmt.Errorf("自动迁移失败: %v", err)
	}

	gormDB = db
	fmt.Println("[INFO] MySQL + GORM 数据库初始化成功")
	return nil
}

// checkGormDB 检查 GORM 数据库连接是否可用
func checkGormDB(c *gin.Context) bool {
	if gormDB == nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "MySQL 数据库未连接，请先配置并启动 MySQL 服务",
		})
		return false
	}
	return true
}

// CreateStudentV3 创建学生信息（POST /v3/students）
func CreateStudentV3(c *gin.Context) {
	if !checkGormDB(c) {
		return
	}

	var student models.StudentV3

	if err := c.ShouldBindJSON(&student); err != nil {
		fmt.Printf("[ERROR] V3 数据绑定失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求数据格式错误: " + err.Error(),
		})
		return
	}

	// 使用 GORM 创建记录
	if err := gormDB.Create(&student).Error; err != nil {
		fmt.Printf("[ERROR] V3 创建学生失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "创建学生信息失败: " + err.Error(),
		})
		return
	}

	fmt.Printf("[INFO] V3 创建学生成功: ID=%d, Name=%s, Age=%d, Grade=%s\n",
		student.ID, student.Name, student.Age, student.Grade)

	c.JSON(http.StatusCreated, gin.H{
		"message": "学生信息创建成功",
		"student": student,
	})
}

// GetStudentsV3 获取所有学生信息（GET /v3/students）
func GetStudentsV3(c *gin.Context) {
	if !checkGormDB(c) {
		return
	}

	var students []models.StudentV3

	// 使用 GORM 查询所有记录
	if err := gormDB.Find(&students).Error; err != nil {
		fmt.Printf("[ERROR] V3 查询学生列表失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取学生信息失败: " + err.Error(),
		})
		return
	}

	if students == nil {
		students = []models.StudentV3{}
	}

	fmt.Printf("[INFO] V3 获取所有学生信息，当前学生数量: %d\n", len(students))
	c.JSON(http.StatusOK, gin.H{
		"students": students,
	})
}

// GetStudentV3 获取单个学生信息（GET /v3/students/:id）
func GetStudentV3(c *gin.Context) {
	if !checkGormDB(c) {
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("[ERROR] V3 无效的学生ID: %s\n", idStr)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的学生ID",
		})
		return
	}

	var student models.StudentV3
	// 使用 GORM 查询单个记录
	if err := gormDB.First(&student, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			fmt.Printf("[WARN] V3 未找到学生: ID=%d\n", id)
			c.JSON(http.StatusNotFound, gin.H{
				"error": fmt.Sprintf("未找到ID为 %d 的学生信息", id),
			})
			return
		}
		fmt.Printf("[ERROR] V3 查询学生失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取学生信息失败: " + err.Error(),
		})
		return
	}

	fmt.Printf("[INFO] V3 找到学生信息: ID=%d, Name=%s\n", student.ID, student.Name)
	c.JSON(http.StatusOK, gin.H{
		"student": student,
	})
}

// UpdateStudentV3 更新学生信息（PUT /v3/students/:id）
func UpdateStudentV3(c *gin.Context) {
	if !checkGormDB(c) {
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("[ERROR] V3 无效的学生ID: %s\n", idStr)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的学生ID",
		})
		return
	}

	// 先查找学生是否存在
	var student models.StudentV3
	if err := gormDB.First(&student, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			fmt.Printf("[WARN] V3 未找到学生: ID=%d\n", id)
			c.JSON(http.StatusNotFound, gin.H{
				"error": fmt.Sprintf("未找到ID为 %d 的学生信息", id),
			})
			return
		}
		fmt.Printf("[ERROR] V3 查询学生失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取学生信息失败: " + err.Error(),
		})
		return
	}

	// 绑定更新数据
	var updateData models.StudentV3
	if err := c.ShouldBindJSON(&updateData); err != nil {
		fmt.Printf("[ERROR] V3 数据绑定失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求数据格式错误: " + err.Error(),
		})
		return
	}

	// 使用 GORM 更新记录
	if err := gormDB.Model(&student).Updates(map[string]interface{}{
		"name":  updateData.Name,
		"age":   updateData.Age,
		"grade": updateData.Grade,
	}).Error; err != nil {
		fmt.Printf("[ERROR] V3 更新学生失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "更新学生信息失败: " + err.Error(),
		})
		return
	}

	// 重新查询获取更新后的数据
	gormDB.First(&student, id)

	fmt.Printf("[INFO] V3 更新学生成功: ID=%d, Name=%s, Age=%d, Grade=%s\n",
		student.ID, student.Name, student.Age, student.Grade)

	c.JSON(http.StatusOK, gin.H{
		"message": "学生信息更新成功",
		"student": student,
	})
}

// DeleteStudentV3 删除学生信息（DELETE /v3/students/:id）
func DeleteStudentV3(c *gin.Context) {
	if !checkGormDB(c) {
		return
	}

	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("[ERROR] V3 无效的学生ID: %s\n", idStr)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的学生ID",
		})
		return
	}

	// 使用 GORM 删除记录
	result := gormDB.Delete(&models.StudentV3{}, id)
	if result.Error != nil {
		fmt.Printf("[ERROR] V3 删除学生失败: %v\n", result.Error)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "删除学生信息失败: " + result.Error.Error(),
		})
		return
	}

	if result.RowsAffected == 0 {
		fmt.Printf("[WARN] V3 未找到学生: ID=%d\n", id)
		c.JSON(http.StatusNotFound, gin.H{
			"error": fmt.Sprintf("未找到ID为 %d 的学生信息", id),
		})
		return
	}

	fmt.Printf("[INFO] V3 删除学生成功: ID=%d\n", id)
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("学生信息 (ID=%d) 删除成功", id),
	})
}
