package router

import (
	"music-score-server/internal/controller"
	"music-score-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterMarkShortcutRoute 记号快捷键路由：按用户 + 记号分类读写
func RegisterMarkShortcutRoute(r *gin.Engine) {
	group := r.Group("/api/mark-shortcut", middleware.TokenAuth)
	group.GET("/list", controller.MarkShortcutController{}.List)
	group.POST("/save", controller.MarkShortcutController{}.Save)
}
