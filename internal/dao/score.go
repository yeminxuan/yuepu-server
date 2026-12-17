package dao

import (
	"database/sql"
	"music-8-pu-server/internal/model/entity"
	"music-8-pu-server/pkg/db"
)

// List 查询当前用户的曲谱列表（不返回 content）
func List(username string) ([]entity.Score, error) {
	const q = `SELECT id, score_type, title, artist, username, created_at, updated_at
		FROM score WHERE username = ? ORDER BY updated_at DESC`
	list := make([]entity.Score, 0)
	if err := db.DB.Select(&list, q, username); err != nil {
		return nil, err
	}
	return list, nil
}

// Detail 查询单条曲谱
func Detail(id int64, username string) (*entity.Score, error) {
	const q = `SELECT id, score_type, title, artist, content, username, created_at, updated_at
		FROM score WHERE id = ? AND username = ?`
	var score entity.Score
	if err := db.DB.Get(&score, q, id, username); err != nil {
		return nil, err
	}
	return &score, nil
}

// Save 新增或更新曲谱，返回主键
func Save(score *entity.Score) (int64, error) {
	if score.ID > 0 {
		const q = `UPDATE score SET title = ?, artist = ?, content = ?, updated_at = NOW()
			WHERE id = ? AND username = ?`
		res, err := db.DB.Exec(q, score.Title, score.Artist, score.Content, score.ID, score.Username)
		if err != nil {
			return 0, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			if _, err := Detail(score.ID, score.Username); err != nil {
				return 0, err
			}
		}
		return score.ID, nil
	}

	const q = `INSERT INTO score (score_type, title, artist, content, username, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())`
	res, err := db.DB.Exec(q, score.Type, score.Title, score.Artist, score.Content, score.Username)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Delete 删除曲谱
func Delete(id int64, username string) error {
	const q = `DELETE FROM score WHERE id = ? AND username = ?`
	res, err := db.DB.Exec(q, id, username)
	if err == nil {
		if n, _ := res.RowsAffected(); n == 0 {
			return sql.ErrNoRows
		}
	}
	return err
}
