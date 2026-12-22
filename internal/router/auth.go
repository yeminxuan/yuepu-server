package router

import (
	"music-score-server/internal/controller"
	"music-score-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterHealthRoute 健康检查
func RegisterHealthRoute(r *gin.Engine) {
	r.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"code": 200, "msg": "ok"})
	})
}

// RegisterAuthRoute 登录路由
func RegisterAuthRoute(r *gin.Engine) {
	group := r.Group("/api/auth")
	{
		group.POST("/register", controller.AuthController{}.Register)
		group.GET("/me", middleware.TokenAuth, controller.AuthController{}.Me)
		group.POST("/logout", middleware.TokenAuth, controller.AuthController{}.Logout)
		group.POST("/login", controller.AuthController{}.Login)
	}
}
