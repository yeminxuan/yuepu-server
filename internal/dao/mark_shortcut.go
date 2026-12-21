package dao

import (
	"database/sql"
	"encoding/json"
	"errors"

	"music-8-pu-server/internal/model/req"
	"music-8-pu-server/pkg/db"
)

// ErrMarkShortcutConflict 表示服务端记录已被其他会话更新，客户端版本号过期。
var ErrMarkShortcutConflict = errors.New("mark shortcut conflict")

const markShortcutTimeFormat = "%Y-%m-%d %H:%i:%s"

// MarkShortcuts 读取用户在全部记号分类上的快捷键配置。
func MarkShortcuts(username string) ([]req.MarkShortcut, error) {
	rows, err := db.DB.Query(`SELECT mark_group,content,DATE_FORMAT(updated_at,?) FROM mark_shortcut
 WHERE username=? ORDER BY mark_group`, markShortcutTimeFormat, username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []req.MarkShortcut{}
	for rows.Next() {
		var item req.MarkShortcut
		var data []byte
		if err = rows.Scan(&item.Group, &data, &item.UpdatedAt); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(data, &item.Keys); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

// SaveMarkShortcut 保存单个分类的快捷键；updatedAt 与服务端不一致时返回冲突。
func SaveMarkShortcut(username string, item req.MarkShortcut) error {
	data, err := json.Marshal(item.Keys)
	if err != nil {
		return err
	}
	tx, err := db.GetTx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var current sql.NullString
	err = tx.QueryRow(`SELECT DATE_FORMAT(updated_at,?) FROM mark_shortcut
 WHERE username=? AND mark_group=? FOR UPDATE`, markShortcutTimeFormat, username, item.Group).Scan(&current)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if err == nil && current.String != item.UpdatedAt {
		return ErrMarkShortcutConflict
	}
	if _, err = tx.Exec(`INSERT INTO mark_shortcut(username,mark_group,content) VALUES(?,?,?)
 ON DUPLICATE KEY UPDATE content=VALUES(content),updated_at=CURRENT_TIMESTAMP`,
		username, item.Group, string(data)); err != nil {
		return err
	}
	return tx.Commit()
}
