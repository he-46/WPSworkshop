package v3

import (
	v3controller "gin/controllers/v3"

	"github.com/gin-gonic/gin"
)

// SetupStudentRoutes 设置 v3 版本的学生信息相关路由
func SetupStudentRoutes(r *gin.RouterGroup) {
	// 创建学生信息（POST 请求）
	r.POST("/students", v3controller.CreateStudent)

	// 获取所有学生信息（GET 请求）
	r.GET("/students", v3controller.GetStudents)

	// 获取单个学生信息（GET 请求）
	r.GET("/students/:id", v3controller.GetStudent)

	// 更新学生信息（PUT 请求）
	r.PUT("/students/:id", v3controller.UpdateStudent)

	// 删除学生信息（DELETE 请求）
	r.DELETE("/students/:id", v3controller.DeleteStudent)
}
