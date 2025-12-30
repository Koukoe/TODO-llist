package main

import (
	"TODO-list/conf"
	"TODO-list/middleware"
	"TODO-list/pkg/database"
	"TODO-list/router"

	"github.com/gin-gonic/gin"
)

func main() {
	if err := conf.Load(); err != nil {
		panic("加载配置文件失败: " + err.Error())
	}

	database.Init()

	r := gin.Default()
	router.RegisterPublicRoutes(r)

	protected := r.Group("/api/v1")
	protected.Use(middleware.JWTAuth())
	router.RegisterProtectedRoutes(protected)

	r.Run()
}
