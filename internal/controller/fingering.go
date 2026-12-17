package controller

import (
	"github.com/gin-gonic/gin"
	"music-8-pu-server/internal/dao"
	"music-8-pu-server/internal/middleware"
	"music-8-pu-server/internal/model/req"
	"music-8-pu-server/pkg/response"
	"strings"
)

type FingeringController struct{}

func (FingeringController) List(c *gin.Context) {
	rows, err := dao.Fingerings(middleware.CurrentUsername(c))
	if err != nil {
		response.Fail(c, 500, "读取指法失败")
		return
	}
	response.Success(c, rows)
}
func (FingeringController) Save(c *gin.Context) {
	var f req.Fingering
	if c.ShouldBindJSON(&f) != nil || len(f.Name) == 0 || !strings.ContainsAny(f.Name[:1], "ABCDEFG") {
		response.Fail(c, 400, "和弦名或指法不合法")
		return
	}
	if dao.SaveFingering(middleware.CurrentUsername(c), f) != nil {
		response.Fail(c, 500, "保存指法失败")
		return
	}
	response.Success(c, nil, "保存成功")
}
