package controller

import (
	"errors"

	"github.com/gin-gonic/gin"
	"music-score-server/internal/dao"
	"music-score-server/internal/middleware"
	"music-score-server/internal/model/req"
	"music-score-server/pkg/response"
)

type MarkShortcutController struct{}

// markShortcutGroups 允许的分类 id，与前端 MARK_GROUP_IDS 保持一致
var markShortcutGroups = map[string]bool{
	"common": true, "dynamics": true, "piano": true, "chinese-zither": true,
	"chinese-fiddle": true, "chinese-lute": true, "bamboo-flute": true, "guitar": true,
}

func (MarkShortcutController) List(c *gin.Context) {
	rows, err := dao.MarkShortcuts(middleware.CurrentUserID(c))
	if err != nil {
		response.Fail(c, 500, "读取记号快捷键失败")
		return
	}
	response.Success(c, rows)
}

func (MarkShortcutController) Save(c *gin.Context) {
	var body req.MarkShortcut
	if c.ShouldBindJSON(&body) != nil || !markShortcutGroups[body.Group] {
		response.Fail(c, 400, "记号快捷键配置不合法")
		return
	}
	err := dao.SaveMarkShortcut(middleware.CurrentUserID(c), body)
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
