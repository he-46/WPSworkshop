package v3

import (
	"fmt"
	"net/http"
	"strconv"

	"gin/db"
	"gin/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// checkDB 检查 GORM 数据库连接是否可用
func checkDB(c *gin.Context) bool {
	if !db.IsGormReady() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"error": "MySQL 数据库未连接，请先配置并启动 MySQL 服务",
		})
		return false
	}
	return true
}

// CreateStudent 创建学生信息（POST /v3/students）
func CreateStudent(c *gin.Context) {
	if !checkDB(c) {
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

	if err := db.GormDB.Create(&student).Error; err != nil {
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

// GetStudents 获取所有学生信息（GET /v3/students）
func GetStudents(c *gin.Context) {
	if !checkDB(c) {
		return
	}

	var students []models.StudentV3

	if err := db.GormDB.Find(&students).Error; err != nil {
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

// GetStudent 获取单个学生信息（GET /v3/students/:id）
func GetStudent(c *gin.Context) {
	if !checkDB(c) {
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
	if err := db.GormDB.First(&student, id).Error; err != nil {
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

// UpdateStudent 更新学生信息（PUT /v3/students/:id）
func UpdateStudent(c *gin.Context) {
	if !checkDB(c) {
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
	if err := db.GormDB.First(&student, id).Error; err != nil {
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

	var updateData models.StudentV3
	if err := c.ShouldBindJSON(&updateData); err != nil {
		fmt.Printf("[ERROR] V3 数据绑定失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求数据格式错误: " + err.Error(),
		})
		return
	}

	if err := db.GormDB.Model(&student).Updates(map[string]interface{}{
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

	db.GormDB.First(&student, id)

	fmt.Printf("[INFO] V3 更新学生成功: ID=%d, Name=%s, Age=%d, Grade=%s\n",
		student.ID, student.Name, student.Age, student.Grade)

	c.JSON(http.StatusOK, gin.H{
		"message": "学生信息更新成功",
		"student": student,
	})
}

// DeleteStudent 删除学生信息（DELETE /v3/students/:id）
func DeleteStudent(c *gin.Context) {
	if !checkDB(c) {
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

	result := db.GormDB.Delete(&models.StudentV3{}, id)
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
