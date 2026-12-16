package response

import "github.com/gin-gonic/gin"

// Result 统一响应结构
type Result struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

// Success 成功响应
func Success(c *gin.Context, data interface{}, msg ...string) {
	m := "查询成功"
	if len(msg) > 0 {
		m = msg[0]
	}
	c.JSON(200, Result{
		Code: 200,
		Msg:  m,
		Data: data,
	})
}

// Fail 业务失败响应（HTTP 200 + 业务码）
func Fail(c *gin.Context, code int, msg string) {
	c.JSON(200, Result{
		Code: code,
		Msg:  msg,
	})
}
