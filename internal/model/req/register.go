package req

// RegisterReq 注册请求：仅通过 Apifox/Postman 等工具手动调用，前端登录页不提供注册入口
// 密码与登录一致，需先用 /get_public_key 的公钥 RSA 加密
type RegisterReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}
