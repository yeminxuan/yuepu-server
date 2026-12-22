package middleware

import (
	"music-score-server/internal/dao"
	"net/http"
	"strings"

	"music-score-server/utils/token"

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
	digest := token.Digest(tokenStr)
	active, err := dao.ActiveSession(ctx.Request.Context(), claims.UserID, digest)
	if err != nil {
		ctx.AbortWithStatusJSON(503, gin.H{"code": 503, "msg": "服务暂不可用"})
		return
	}
	if !active {
		ctx.AbortWithStatusJSON(401, gin.H{"code": 401, "msg": "请重新登录"})
		return
	}
	ctx.Set("digest", digest)
	ctx.Set("user_id", claims.UserID)
	ctx.Set("username", claims.Username)
	ctx.Next()
}

// CurrentUserID 读取当前登录用户 id
func CurrentUserID(ctx *gin.Context) int64 {
	if v, ok := ctx.Get("user_id"); ok {
		if id, ok := v.(int64); ok {
			return id
		}
	}
	return 0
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
