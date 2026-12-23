package req

// LoginReq 登录请求
type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
	// DeviceId 设备标识，由客户端生成并持久化，必填；多设备登录按此维度隔离会话
	DeviceId string `json:"deviceId"`
	// DeviceName 设备展示名，选填，仅用于设备列表展示
	DeviceName string `json:"deviceName"`
	// Remember 记住我：勾选后 30 天内免登录
	Remember bool `json:"remember"`
	// KickDeviceIds 设备数量达上限时，指定要挤出的设备标识，可多选
	KickDeviceIds []string `json:"kickDeviceIds"`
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
