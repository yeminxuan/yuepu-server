package controller

import (
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"music-score-server/internal/dao"
	"music-score-server/internal/middleware"
	"music-score-server/internal/model/req"
	"music-score-server/internal/service"
	"music-score-server/pkg/response"
)

type AuthController struct{}

func (AuthController) Register(c *gin.Context) {
	var r req.LoginReq
	if c.ShouldBindJSON(&r) != nil {
		response.Fail(c, 400, "请输入账号与密码")
		return
	}
	err := service.Register(r)
	var sqlErr *mysql.MySQLError
	switch {
	case err == nil:
		response.Success(c, nil, "注册成功")
	case err == service.ErrFormat:
		response.Fail(c, 400, err.Error())
	case errors.As(err, &sqlErr) && sqlErr.Number == 1062:
		response.Fail(c, 409, "用户名已存在")
	default:
		response.Fail(c, 500, "注册失败")
	}
}
func (AuthController) Login(c *gin.Context) {
	var r req.LoginReq
	if c.ShouldBindJSON(&r) != nil {
		response.Fail(c, 400, "请输入账号与密码")
		return
	}
	session, err := service.Login(c.Request.Context(), r)
	switch err {
	case nil:
		response.Success(c, session, "登录成功")
	case service.ErrSession:
		c.JSON(503, response.Result{Code: 503, Msg: err.Error()})
	case service.ErrLocked, service.ErrLogin:
		response.Fail(c, 401, err.Error())
	default:
		response.Fail(c, 500, "登录失败")
	}
}
func (AuthController) Me(c *gin.Context) {
	response.Success(c, gin.H{"username": middleware.CurrentUsername(c)})
}
func (AuthController) Logout(c *gin.Context) {
	if dao.Logout(c.Request.Context(), middleware.CurrentUserID(c), c.GetString("digest")) != nil {
		c.JSON(503, response.Result{Code: 503, Msg: "退出失败，请重试"})
		return
	}
	response.Success(c, nil)
}
