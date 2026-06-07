package routers

import (
	"bubble/controller"
	"bubble/middlewares"
	"bubble/setting"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	if setting.Conf.Release {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()
	r.Static("/static", "static")
	r.LoadHTMLGlob("templates/*")
	r.GET("/", controller.IndexHandler)

	// 注册登录（公开）
	r.POST("/register", controller.Register)
	r.POST("/login", controller.Login)

	// v1（需要登录）
	v1Group := r.Group("v1")
	v1Group.Use(middlewares.AuthMiddleware())
	{
		v1Group.POST("/todo", controller.CreateTodo)
		v1Group.GET("/todo", controller.GetTodoList)
		v1Group.PUT("/todo/:id", controller.UpdateATodo)
		v1Group.DELETE("/todo/:id", controller.DeleteATodo)
		v1Group.GET("/rank", controller.GetRank) // ← 加这行
	}
	return r
}
