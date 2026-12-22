package dao

import (
	"context"
	"encoding/json"
	"music-score-server/internal/sf2"
	"music-score-server/pkg/db"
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

// StorePrograms 将文件记录和可用分区原子写入。旧文件补建索引时保留原有预设顺序。
func StorePrograms(ctx context.Context, owner int64, f SoundFont, programs []sf2.Program, existing bool) error {
	tx, err := db.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if !existing {
		_, err = tx.ExecContext(ctx, "INSERT INTO sound_font(id,user_id,name,size,url,presets) VALUES(?,?,?,?,?,?)", f.ID, owner, f.Name, f.Size, f.URL, []byte(f.Presets))
		if err != nil {
			return err
		}
	}
	stmt, err := tx.PrepareContext(ctx, "INSERT INTO sound_font_program(font_id,bank_no,program_no,zones) VALUES(?,?,?,?) ON DUPLICATE KEY UPDATE zones=VALUES(zones)")
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, p := range programs {
		data, err := json.Marshal(p.Zones)
		if err != nil {
			return err
		}
		if _, err = stmt.ExecContext(ctx, f.ID, p.Bank, p.Preset.Preset, data); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// 调用者已通过 FontForUser 验证文件归属。
func ProgramZones(ctx context.Context, fontID string, bank, program int) ([]sf2.Zone, error) {
	var data []byte
	err := db.DB.GetContext(ctx, &data, "SELECT zones FROM sound_font_program WHERE font_id=? AND bank_no=? AND program_no=?", fontID, bank, program)
	if err != nil {
		return nil, err
	}
	var zones []sf2.Zone
	err = json.Unmarshal(data, &zones)
	return zones, err
}

func HasPrograms(ctx context.Context, id string) (bool, error) {
	var found bool
	err := db.DB.GetContext(ctx, &found, "SELECT EXISTS(SELECT 1 FROM sound_font_program WHERE font_id=?)", id)
	return found, err
}

func DeleteFont(ctx context.Context, owner int64, id string) error {
	_, err := db.DB.ExecContext(ctx, "DELETE FROM sound_font WHERE user_id=? AND id=?", owner, id)
	return err
}
