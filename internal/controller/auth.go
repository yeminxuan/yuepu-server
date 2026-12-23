package controller

import (
	"crypto/subtle"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-sql-driver/mysql"
	"music-score-server/config"
	"music-score-server/internal/dao"
	"music-score-server/internal/middleware"
	"music-score-server/internal/model/req"
	"music-score-server/internal/service"
	"music-score-server/pkg/response"
	cryptoUtil "music-score-server/utils/crypto"
)

type AuthController struct{}

var privateKey, publicKey, keyErr = cryptoUtil.GetGpgOrPriKey()

// Register 注册用户，仅通过 Apifox/Postman 等工具手动调用，前端不提供注册入口
// 需在请求头携带 X-Register-Token，值与配置的 register_token 一致，未配置则注册关闭
func (AuthController) Register(c *gin.Context) {
	registerToken := config.GetConfig().RegisterToken
	if subtle.ConstantTimeCompare([]byte(c.GetHeader("X-Register-Token")), []byte(registerToken)) != 1 {
		c.JSON(http.StatusNotFound, response.Result{Code: 404, Msg: "接口不存在"})
		return
	}
	var r req.RegisterReq
	if c.ShouldBindJSON(&r) != nil {
		response.Fail(c, 400, "请输入账号与密码")
		return
	}
	// 密码与登录一致，前端用公钥加密后提交
	loginPwd, err := cryptoUtil.DeCryptRsaPassWord(privateKey, r.Password)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	r.Password = loginPwd
	err = service.Register(r)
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

// GetPublicKey 下发 RSA 公钥，前端用其加密登录密码
func (AuthController) GetPublicKey(c *gin.Context) {
	if keyErr != nil {
		response.Fail(c, 400, "public key generate failed")
		return
	}
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		response.Fail(c, 400, "public key generate failed")
		return
	}
	publicKeyPem := pem.EncodeToMemory(
		&pem.Block{
			Type:  "PUBLIC KEY",
			Bytes: publicKeyBytes,
		},
	)
	response.Success(c, string(publicKeyPem))
}

func (AuthController) Login(c *gin.Context) {
	var r req.LoginReq
	if c.ShouldBindJSON(&r) != nil {
		response.Fail(c, 400, "请输入账号与密码")
		return
	}
	// 调用私钥解密方法
	loginPwd, err := cryptoUtil.DeCryptRsaPassWord(privateKey, r.Password)
	if err != nil {
		response.Fail(c, 400, err.Error())
		return
	}
	r.Password = loginPwd
	session, err := service.Login(c.Request.Context(), r, c.ClientIP())
	var limit *service.DeviceLimitError
	switch {
	case err == nil:
		response.Success(c, session, "登录成功")
	case errors.As(err, &limit):
		// 设备达上限：返回设备列表，由前端选择要挤出的设备后重新登录
		c.JSON(http.StatusOK, response.Result{Code: 409, Msg: limit.Error(), Data: gin.H{"devices": limit.Devices}})
	case errors.Is(err, service.ErrSession):
		c.JSON(503, response.Result{Code: 503, Msg: err.Error()})
	case errors.Is(err, service.ErrLocked), errors.Is(err, service.ErrLogin), errors.Is(err, service.ErrDeviceRequired), errors.Is(err, service.ErrDeviceFormat):
		response.Fail(c, 401, err.Error())
	default:
		response.Fail(c, 500, "登录失败")
	}
}

// Refresh 静默续期：剩余不足 6 小时签发 24 小时新令牌，否则返回当前令牌
func (AuthController) Refresh(c *gin.Context) {
	newToken, err := service.Refresh(
		c.Request.Context(),
		middleware.CurrentUserID(c),
		middleware.CurrentUsername(c),
		middleware.CurrentDeviceID(c),
		middleware.CurrentExpiresAt(c),
		c.GetString("token"),
	)
	if err != nil {
		c.JSON(503, response.Result{Code: 503, Msg: err.Error()})
		return
	}
	response.Success(c, gin.H{"token": newToken}, "刷新token成功")
}

func (AuthController) Logout(c *gin.Context) {
	if dao.Logout(c.Request.Context(), middleware.CurrentUserID(c), middleware.CurrentDeviceID(c), c.GetString("digest")) != nil {
		c.JSON(503, response.Result{Code: 503, Msg: "退出失败，请重试"})
		return
	}
	response.Success(c, nil)
}
