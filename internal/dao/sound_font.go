package dao

import (
	"context"
	"encoding/json"
	"music-8-pu-server/pkg/db"
)

// SoundFont 保存列表元数据。内部存储地址仅供服务端读取，禁止序列化到接口响应。
type SoundFont struct {
	ID      string          `json:"id"`
	Name    string          `json:"name"`
	Size    int64           `json:"size"`
	URL     string          `json:"-"`
	Presets json.RawMessage `json:"presets"`
}

// ListFonts 只读取预设信息，避免列表页下载音色文件。
func ListFonts(ctx context.Context, owner int64) ([]SoundFont, error) {
	list := []SoundFont{}
	err := db.DB.SelectContext(ctx, &list, "SELECT id, name, size, presets FROM sound_font WHERE user_id=? ORDER BY created_at DESC", owner)
	return list, err
}

// FontForUser 同时检查账号和文件编号，其他账号的音色与不存在的文件返回相同结果。
func FontForUser(ctx context.Context, owner int64, id string) (SoundFont, error) {
	var f SoundFont
	err := db.DB.GetContext(ctx, &f, "SELECT id, name, size, url, presets FROM sound_font WHERE user_id=? AND id=?", owner, id)
	return f, err
}

func InsertFont(ctx context.Context, owner int64, f SoundFont) error {
	_, err := db.DB.ExecContext(ctx, "INSERT INTO sound_font(id, user_id, name, size, url, presets) VALUES(?,?,?,?,?,?)", f.ID, owner, f.Name, f.Size, f.URL, []byte(f.Presets))
	return err
}

func DeleteFont(ctx context.Context, owner int64, id string) error {
	_, err := db.DB.ExecContext(ctx, "DELETE FROM sound_font WHERE user_id=? AND id=?", owner, id)
	return err
}
