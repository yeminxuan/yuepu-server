package req

// LoginReq 登录请求
type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ScoreSaveReq 保存曲谱（id 为空新增，否则更新）
type ScoreSaveReq struct {
	ID      int64  `json:"id"`
	Title   string `json:"title" binding:"required"`
	Artist  string `json:"artist"`
	Content string `json:"content" binding:"required"`
}

// ScoreDeleteReq 删除曲谱
type ScoreDeleteReq struct {
	ID int64 `json:"id" binding:"required"`
}
