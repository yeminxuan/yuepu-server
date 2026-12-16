package middleware

import (
	"net/http"
	"strings"

	"music-8-pu-server/utils/token"

	"github.com/gin-gonic/gin"
)

// TokenAuth token验证中间件
func TokenAuth(ctx *gin.Context) {
	// 放行OPTIONS预检请求
	if ctx.Request.Method == http.MethodOptions {
		ctx.Next()
		return
	}

	tokenStr := strings.TrimPrefix(ctx.GetHeader("Authorization"), "Bearer ")
	isValid, claims := token.VerifyJwtToken(tokenStr)
	if !isValid || claims == nil {
		ctx.JSON(http.StatusUnauthorized, gin.H{
			"code": 401,
			"msg":  "token已过期，请重新登录",
		})
		ctx.Abort()
		return
	}

	// 将用户信息存入context
	ctx.Set("username", claims.Username)
	ctx.Next()
}

// CurrentUsername 读取当前登录用户名
func CurrentUsername(ctx *gin.Context) string {
	if v, ok := ctx.Get("username"); ok {
		if name, ok := v.(string); ok {
			return name
		}
	}
	return ""
}
