package router

import (
	"TODO-list/api"

	"github.com/gin-gonic/gin"
)

// RegisterPublicRoutes 注册公共路由
func RegisterPublicRoutes(r *gin.Engine) {
	// 用户模块
	r.POST("/api/v1/users/register", api.Register)
	r.POST("/api/v1/users/login", api.Login)
}

// RegisterProtectedRoutes 注册受保护的路由
func RegisterProtectedRoutes(rg *gin.RouterGroup) {
	// 事务模块
	rg.POST("/tasks", api.CreateTask)
	rg.PATCH("/tasks/:id/status", api.UpdateTaskStatus)
	rg.PATCH("/tasks/status", api.UpdateTasksStatusByScope)
	rg.GET("/tasks", api.GetTasks)
	rg.DELETE("/tasks/:id", api.DeleteTask)
	rg.DELETE("/tasks", api.DeleteTasksByScope)
}
