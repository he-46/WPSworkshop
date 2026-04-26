package v2

import (
	v2controller "gin/controllers/v2"

	"github.com/gin-gonic/gin"
)

// SetupStudentRoutes 设置 v2 版本的学生信息相关路由
func SetupStudentRoutes(r *gin.RouterGroup) {
	// 创建学生信息（POST 请求）
	r.POST("/students", v2controller.CreateStudent)

	// 获取所有学生信息（GET 请求）
	r.GET("/students", v2controller.GetStudents)

	// 获取单个学生信息（GET 请求）
	r.GET("/students/:id", v2controller.GetStudent)

	// 更新学生信息（PUT 请求）
	r.PUT("/students/:id", v2controller.UpdateStudent)

	// 删除学生信息（DELETE 请求）
	r.DELETE("/students/:id", v2controller.DeleteStudent)
}
