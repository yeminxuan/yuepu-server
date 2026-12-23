package router

import (
	"music-score-server/config"
	"music-score-server/internal/controller"
	"music-score-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterAuthRoute 登录路由
func RegisterAuthRoute(r *gin.Engine) {
	// 登录密码走 RSA 加密，前端需先取公钥
	r.GET("/get_public_key", controller.AuthController{}.GetPublicKey)
	group := r.Group("/auth")
	{
		group.POST("/refresh", middleware.TokenAuth, controller.AuthController{}.Refresh)
		group.POST("/logout", middleware.TokenAuth, controller.AuthController{}.Logout)
		group.POST("/login", controller.AuthController{}.Login)
		// 注册仅用于运维，未配置注册口令时不注册路由
		if config.GetConfig().RegisterToken != "" {
			group.POST("/register", controller.AuthController{}.Register)
		}
	}
}
