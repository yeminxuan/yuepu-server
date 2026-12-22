package router

import (
	"music-score-server/internal/controller"
	"music-score-server/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterScoreRoute 曲谱路由
func RegisterScoreRoute(r *gin.Engine) {
	fonts := r.Group("/api/sound-font", middleware.TokenAuth)
	fonts.GET("/list", controller.SoundFontController{}.List)
	fonts.GET("/program", controller.SoundFontController{}.Program)
	fonts.GET("/sample", controller.SoundFontController{}.Sample)
	fonts.GET("/file", controller.SoundFontController{}.File)
	fonts.POST("/upload", controller.SoundFontController{}.Upload)
	fonts.POST("/delete", controller.SoundFontController{}.Delete)
	fingerings := r.Group("/api/fingering", middleware.TokenAuth)
	fingerings.GET("/list", controller.FingeringController{}.List)
	fingerings.POST("/save", controller.FingeringController{}.Save)
	group := r.Group("/api/score", middleware.TokenAuth)
	{
		group.GET("/list", controller.ScoreController{}.List)
		group.GET("/detail", controller.ScoreController{}.Detail)
		group.POST("/save", controller.ScoreController{}.Save)
		group.POST("/delete", controller.ScoreController{}.Delete)
	}
}
