package controller

import (
	"music-8-pu-server/config"
	"music-8-pu-server/internal/model/req"
	"music-8-pu-server/pkg/response"
	"music-8-pu-server/utils/token"

	"github.com/gin-gonic/gin"
)

// AuthController 登录相关
type AuthController struct{}

// Login 演示登录：账号密码取自配置文件，接入自己的用户体系后替换
func (AuthController) Login(ctx *gin.Context) {
	var r req.LoginReq
	if err := ctx.ShouldBindJSON(&r); err != nil {
		response.Fail(ctx, 400, "请输入账号与密码")
		return
	}

	cfg := config.GetConfig()
	if r.Username != cfg.Auth.Username || r.Password != cfg.Auth.Password {
		response.Fail(ctx, 401, "账号或密码错误")
		return
	}

	tokenStr, expiresAt := token.CreateToken(r.Username)
	response.Success(ctx, gin.H{
		"token":     tokenStr,
		"username":  r.Username,
		"expiresAt": expiresAt,
	}, "登录成功")
}
