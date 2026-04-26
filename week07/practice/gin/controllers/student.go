package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"gin/models"

	"github.com/gin-gonic/gin"
)

// students 模拟数据存储（内存中的切片）
var students = []models.Student{}
var nextID = 1

// CreateStudent 创建学生信息（POST /students）
func CreateStudent(c *gin.Context) {
	var student models.Student

	// 将请求体中的 JSON 数据绑定到 Student 结构体
	if err := c.ShouldBindJSON(&student); err != nil {
		fmt.Printf("[ERROR] 数据绑定失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求数据格式错误: " + err.Error(),
		})
		return
	}

	// 分配 ID
	student.ID = nextID
	nextID++

	// 将学生信息存入切片
	students = append(students, student)

	fmt.Printf("[INFO] 创建学生成功: ID=%d, Name=%s, Age=%d, Grade=%s\n",
		student.ID, student.Name, student.Age, student.Grade)

	c.JSON(http.StatusCreated, gin.H{
		"message": "学生信息创建成功",
		"student": student,
	})
}

// GetStudents 获取所有学生信息（GET /students）
func GetStudents(c *gin.Context) {
	fmt.Printf("[INFO] 获取所有学生信息，当前学生数量: %d\n", len(students))

	if len(students) == 0 {
		c.JSON(http.StatusOK, gin.H{
			"students": []models.Student{},
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"students": students,
	})
}

// GetStudent 获取单个学生信息（GET /students/:id）
func GetStudent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("[ERROR] 无效的学生ID: %s\n", idStr)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的学生ID",
		})
		return
	}

	for _, student := range students {
		if student.ID == id {
			fmt.Printf("[INFO] 找到学生信息: ID=%d, Name=%s\n", student.ID, student.Name)
			c.JSON(http.StatusOK, gin.H{
				"student": student,
			})
			return
		}
	}

	fmt.Printf("[WARN] 未找到学生: ID=%d\n", id)
	c.JSON(http.StatusNotFound, gin.H{
		"error": fmt.Sprintf("未找到ID为 %d 的学生信息", id),
	})
}

// UpdateStudent 更新学生信息（PUT /students/:id）
func UpdateStudent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("[ERROR] 无效的学生ID: %s\n", idStr)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的学生ID",
		})
		return
	}

	// 查找学生
	index := -1
	for i, student := range students {
		if student.ID == id {
			index = i
			break
		}
	}

	if index == -1 {
		fmt.Printf("[WARN] 未找到学生: ID=%d\n", id)
		c.JSON(http.StatusNotFound, gin.H{
			"error": fmt.Sprintf("未找到ID为 %d 的学生信息", id),
		})
		return
	}

	// 绑定更新数据
	var updatedStudent models.Student
	if err := c.ShouldBindJSON(&updatedStudent); err != nil {
		fmt.Printf("[ERROR] 数据绑定失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求数据格式错误: " + err.Error(),
		})
		return
	}

	// 保留原 ID，更新其他字段
	updatedStudent.ID = id
	students[index] = updatedStudent

	fmt.Printf("[INFO] 更新学生成功: ID=%d, Name=%s, Age=%d, Grade=%s\n",
		updatedStudent.ID, updatedStudent.Name, updatedStudent.Age, updatedStudent.Grade)

	c.JSON(http.StatusOK, gin.H{
		"message": "学生信息更新成功",
		"student": updatedStudent,
	})
}

// DeleteStudent 删除学生信息（DELETE /students/:id）
func DeleteStudent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("[ERROR] 无效的学生ID: %s\n", idStr)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的学生ID",
		})
		return
	}

	// 查找学生
	index := -1
	for i, student := range students {
		if student.ID == id {
			index = i
			break
		}
	}

	if index == -1 {
		fmt.Printf("[WARN] 未找到学生: ID=%d\n", id)
		c.JSON(http.StatusNotFound, gin.H{
			"error": fmt.Sprintf("未找到ID为 %d 的学生信息", id),
		})
		return
	}

	// 从切片中删除
	deletedStudent := students[index]
	students = append(students[:index], students[index+1:]...)

	fmt.Printf("[INFO] 删除学生成功: ID=%d, Name=%s\n", deletedStudent.ID, deletedStudent.Name)

	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("学生 %s (ID=%d) 信息删除成功", deletedStudent.Name, deletedStudent.ID),
	})
}
