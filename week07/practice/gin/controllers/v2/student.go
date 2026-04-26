package v2

import (
	"database/sql"
	"fmt"
	"net/http"
	"strconv"

	"gin/db"
	"gin/models"

	"github.com/gin-gonic/gin"
)

// CreateStudent 创建学生信息（POST /v2/students）
func CreateStudent(c *gin.Context) {
	var student models.StudentV2

	if err := c.ShouldBindJSON(&student); err != nil {
		fmt.Printf("[ERROR] V2 数据绑定失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求数据格式错误: " + err.Error(),
		})
		return
	}

	result, err := db.SQLiteDB.Exec(
		"INSERT INTO students (name, age, grade) VALUES (?, ?, ?)",
		student.Name, student.Age, student.Grade,
	)
	if err != nil {
		fmt.Printf("[ERROR] V2 插入学生失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "创建学生信息失败: " + err.Error(),
		})
		return
	}

	id, _ := result.LastInsertId()
	student.ID = int(id)

	fmt.Printf("[INFO] V2 创建学生成功: ID=%d, Name=%s, Age=%d, Grade=%s\n",
		student.ID, student.Name, student.Age, student.Grade)

	c.JSON(http.StatusCreated, gin.H{
		"message": "学生信息创建成功",
		"student": student,
	})
}

// GetStudents 获取所有学生信息（GET /v2/students）
func GetStudents(c *gin.Context) {
	rows, err := db.SQLiteDB.Query("SELECT id, name, age, grade FROM students")
	if err != nil {
		fmt.Printf("[ERROR] V2 查询学生列表失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取学生信息失败: " + err.Error(),
		})
		return
	}
	defer rows.Close()

	var students []models.StudentV2
	for rows.Next() {
		var student models.StudentV2
		if err := rows.Scan(&student.ID, &student.Name, &student.Age, &student.Grade); err != nil {
			fmt.Printf("[ERROR] V2 扫描学生数据失败: %v\n", err)
			continue
		}
		students = append(students, student)
	}

	if students == nil {
		students = []models.StudentV2{}
	}

	fmt.Printf("[INFO] V2 获取所有学生信息，当前学生数量: %d\n", len(students))
	c.JSON(http.StatusOK, gin.H{
		"students": students,
	})
}

// GetStudent 获取单个学生信息（GET /v2/students/:id）
func GetStudent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("[ERROR] V2 无效的学生ID: %s\n", idStr)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的学生ID",
		})
		return
	}

	var student models.StudentV2
	err = db.SQLiteDB.QueryRow(
		"SELECT id, name, age, grade FROM students WHERE id = ?", id,
	).Scan(&student.ID, &student.Name, &student.Age, &student.Grade)

	if err == sql.ErrNoRows {
		fmt.Printf("[WARN] V2 未找到学生: ID=%d\n", id)
		c.JSON(http.StatusNotFound, gin.H{
			"error": fmt.Sprintf("未找到ID为 %d 的学生信息", id),
		})
		return
	}
	if err != nil {
		fmt.Printf("[ERROR] V2 查询学生失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "获取学生信息失败: " + err.Error(),
		})
		return
	}

	fmt.Printf("[INFO] V2 找到学生信息: ID=%d, Name=%s\n", student.ID, student.Name)
	c.JSON(http.StatusOK, gin.H{
		"student": student,
	})
}

// UpdateStudent 更新学生信息（PUT /v2/students/:id）
func UpdateStudent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("[ERROR] V2 无效的学生ID: %s\n", idStr)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的学生ID",
		})
		return
	}

	var student models.StudentV2
	if err := c.ShouldBindJSON(&student); err != nil {
		fmt.Printf("[ERROR] V2 数据绑定失败: %v\n", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求数据格式错误: " + err.Error(),
		})
		return
	}

	result, err := db.SQLiteDB.Exec(
		"UPDATE students SET name = ?, age = ?, grade = ? WHERE id = ?",
		student.Name, student.Age, student.Grade, id,
	)
	if err != nil {
		fmt.Printf("[ERROR] V2 更新学生失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "更新学生信息失败: " + err.Error(),
		})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		fmt.Printf("[WARN] V2 未找到学生: ID=%d\n", id)
		c.JSON(http.StatusNotFound, gin.H{
			"error": fmt.Sprintf("未找到ID为 %d 的学生信息", id),
		})
		return
	}

	student.ID = id
	fmt.Printf("[INFO] V2 更新学生成功: ID=%d, Name=%s, Age=%d, Grade=%s\n",
		student.ID, student.Name, student.Age, student.Grade)

	c.JSON(http.StatusOK, gin.H{
		"message": "学生信息更新成功",
		"student": student,
	})
}

// DeleteStudent 删除学生信息（DELETE /v2/students/:id）
func DeleteStudent(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		fmt.Printf("[ERROR] V2 无效的学生ID: %s\n", idStr)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "无效的学生ID",
		})
		return
	}

	result, err := db.SQLiteDB.Exec("DELETE FROM students WHERE id = ?", id)
	if err != nil {
		fmt.Printf("[ERROR] V2 删除学生失败: %v\n", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "删除学生信息失败: " + err.Error(),
		})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		fmt.Printf("[WARN] V2 未找到学生: ID=%d\n", id)
		c.JSON(http.StatusNotFound, gin.H{
			"error": fmt.Sprintf("未找到ID为 %d 的学生信息", id),
		})
		return
	}

	fmt.Printf("[INFO] V2 删除学生成功: ID=%d\n", id)
	c.JSON(http.StatusOK, gin.H{
		"message": fmt.Sprintf("学生信息 (ID=%d) 删除成功", id),
	})
}
