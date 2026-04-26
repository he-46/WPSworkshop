package routes

import (
	"gin/controllers"
	routesv2 "gin/routes/v2"
	routesv3 "gin/routes/v3"
	routesv4 "gin/routes/v4"

	"github.com/gin-gonic/gin"
)

// SetupStudentRoutes 设置所有版本的学生信息相关路由
func SetupStudentRoutes(r *gin.Engine) {
	// v1 版本路由组（内存存储）
	v1 := r.Group("/v1")
	{
		// 创建学生信息（POST 请求）
		v1.POST("/students", controllers.CreateStudent)

		// 获取所有学生信息（GET 请求）
		v1.GET("/students", controllers.GetStudents)

		// 获取单个学生信息（GET 请求）
		v1.GET("/students/:id", controllers.GetStudent)

		// 更新学生信息（PUT 请求）
		v1.PUT("/students/:id", controllers.UpdateStudent)

		// 删除学生信息（DELETE 请求）
		v1.DELETE("/students/:id", controllers.DeleteStudent)
	}

	// v2 版本路由组（SQLite + 原始 SQL）
	v2 := r.Group("/v2")
	routesv2.SetupStudentRoutes(v2)

	// v3 版本路由组（MySQL + GORM）
	v3 := r.Group("/v3")
	routesv3.SetupStudentRoutes(v3)

	// v4 版本路由组（MySQL + GORM + Redis 缓存）
	v4 := r.Group("/v4")
	routesv4.SetupStudentRoutes(v4)
}
