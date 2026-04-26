package v4

import (
	v4controller "gin/controllers/v4"

	"github.com/gin-gonic/gin"
)

// SetupStudentRoutes 设置 v4 版本的学生信息相关路由（带 Redis 缓存）
func SetupStudentRoutes(r *gin.RouterGroup) {
	// 创建学生信息（POST 请求）
	r.POST("/students", v4controller.CreateStudent)

	// 获取所有学生信息（GET 请求）
	r.GET("/students", v4controller.GetStudents)

	// 获取单个学生信息（GET 请求）
	r.GET("/students/:id", v4controller.GetStudent)

	// 更新学生信息（PUT 请求）
	r.PUT("/students/:id", v4controller.UpdateStudent)

	// 删除学生信息（DELETE 请求）
	r.DELETE("/students/:id", v4controller.DeleteStudent)
}
