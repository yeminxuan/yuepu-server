package req

// MarkShortcut 某个记号分类的快捷键配置，按用户 + 分类唯一。
type MarkShortcut struct {
	Group string            `json:"group" binding:"required,max=32"`
	Keys  map[string]string `json:"keys"`
	// UpdatedAt 客户端读取时的版本号，保存时用于检测是否已被其他会话更新
	UpdatedAt string `json:"updatedAt"`
}
