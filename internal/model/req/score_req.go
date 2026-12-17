package req

// LoginReq 登录请求
type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// ScoreSaveReq 保存曲谱（id 为空新增，否则更新）
type ScoreSaveReq struct {
	Version string `json:"version" binding:"omitempty,len=64,hexadecimal"`
	ID      int64  `json:"id"`
	Type    string `json:"type" binding:"max=64"`
	Title   string `json:"title" binding:"required,max=200"`
	Artist  string `json:"artist"`
	Content string `json:"content" binding:"required,json"`
}

// ScoreDeleteReq 删除曲谱
type ScoreDeleteReq struct {
	ID int64 `json:"id" binding:"required"`
}
