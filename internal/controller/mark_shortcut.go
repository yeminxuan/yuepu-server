package controller

import (
	"errors"

	"github.com/gin-gonic/gin"
	"music-8-pu-server/internal/dao"
	"music-8-pu-server/internal/middleware"
	"music-8-pu-server/internal/model/req"
	"music-8-pu-server/pkg/response"
)

type MarkShortcutController struct{}

func (MarkShortcutController) List(c *gin.Context) {
	rows, err := dao.MarkShortcuts(middleware.CurrentUsername(c))
	if err != nil {
		response.Fail(c, 500, "读取记号快捷键失败")
		return
	}
	response.Success(c, rows)
}

func (MarkShortcutController) Save(c *gin.Context) {
	var body req.MarkShortcut
	if c.ShouldBindJSON(&body) != nil {
		response.Fail(c, 400, "记号快捷键配置不合法")
		return
	}
	err := dao.SaveMarkShortcut(middleware.CurrentUsername(c), body)
	if errors.Is(err, dao.ErrMarkShortcutConflict) {
		response.Fail(c, 409, "记号快捷键已在其他页面更新，请重新打开后再保存")
		return
	}
	if err != nil {
		response.Fail(c, 500, "保存记号快捷键失败")
		return
	}
	response.Success(c, nil, "保存成功")
}
