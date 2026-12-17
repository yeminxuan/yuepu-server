package controller

import (
	"database/sql"
	"music-8-pu-server/internal/dao"
	"music-8-pu-server/internal/model/entity"
	"strconv"

	"music-8-pu-server/internal/middleware"
	"music-8-pu-server/internal/model/req"
	"music-8-pu-server/internal/service"
	"music-8-pu-server/pkg/response"

	"github.com/gin-gonic/gin"
)

// ScoreController 曲谱接口
type ScoreController struct{}

var scoreService = service.ScoreService{}

// List 曲谱列表
func (ScoreController) List(ctx *gin.Context) {
	list, err := scoreService.List(middleware.CurrentUsername(ctx))
	if err != nil {
		response.Fail(ctx, 500, "查询失败")
		return
	}
	response.Success(ctx, list)
}

// Detail 曲谱详情
func (ScoreController) Detail(ctx *gin.Context) {
	id, _ := strconv.ParseInt(ctx.Query("id"), 10, 64)
	score, err := scoreService.Detail(id, middleware.CurrentUsername(ctx))
	if err != nil {
		response.Fail(ctx, 404, "曲谱不存在")
		return
	}
	response.Success(ctx, score)
}

// Save 新增 / 更新曲谱
func (ScoreController) Save(ctx *gin.Context) {
	var r req.ScoreSaveReq
	if err := ctx.ShouldBindJSON(&r); err != nil {
		response.Fail(ctx, 400, "参数不合法")
		return
	}
	id, err := scoreService.Save(r, middleware.CurrentUsername(ctx))
	if err == dao.ErrConflict {
		response.Fail(ctx, 409, err.Error())
		return
	}
	if err != nil {
		if err == sql.ErrNoRows {
			response.Fail(ctx, 404, "曲谱不存在")
			return
		}
		response.Fail(ctx, 500, "保存失败")
		return
	}
	response.Success(ctx, gin.H{"id": id, "version": entity.ScoreVersion(r.Content)}, "保存成功")
}

// Delete 删除曲谱
func (ScoreController) Delete(ctx *gin.Context) {
	var r req.ScoreDeleteReq
	if err := ctx.ShouldBindJSON(&r); err != nil {
		response.Fail(ctx, 400, "参数不合法")
		return
	}
	if err := scoreService.Delete(r.ID, middleware.CurrentUsername(ctx)); err != nil {
		if err == sql.ErrNoRows {
			response.Fail(ctx, 404, "曲谱不存在")
			return
		}
		response.Fail(ctx, 500, "删除失败")
		return
	}
	response.Success(ctx, nil, "删除成功")
}
