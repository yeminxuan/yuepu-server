package router

import (
	"music-8-pu-server/internal/controller"
	"music-8-pu-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterScoreRoute 曲谱路由
func RegisterScoreRoute(r *gin.Engine) {
	group := r.Group("/api/score", middleware.TokenAuth)
	{
		group.GET("/list", controller.ScoreController{}.List)
		group.GET("/detail", controller.ScoreController{}.Detail)
		group.POST("/save", controller.ScoreController{}.Save)
		group.POST("/delete", controller.ScoreController{}.Delete)
	}
}
