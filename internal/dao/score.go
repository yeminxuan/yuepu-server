package dao

import (
	"database/sql"
	"errors"
	"music-score-server/internal/model/entity"
	"music-score-server/pkg/db"
)

var ErrConflict = errors.New("曲谱已在其他位置修改")

// List 查询当前用户的曲谱列表（不返回 content）
func List(userID int64) ([]entity.Score, error) {
	const q = `SELECT id, score_type, title, artist, user_id, created_at, updated_at
		FROM score WHERE user_id = ? ORDER BY updated_at DESC`
	list := make([]entity.Score, 0)
	if err := db.DB.Select(&list, q, userID); err != nil {
		return nil, err
	}
	return list, nil
}

// Detail 查询单条曲谱
func Detail(id int64, userID int64) (*entity.Score, error) {
	const q = `SELECT id, score_type, title, artist, content, SHA2(content,256) AS version, user_id, created_at, updated_at
		FROM score WHERE id = ? AND user_id = ?`
	var score entity.Score
	if err := db.DB.Get(&score, q, id, userID); err != nil {
		return nil, err
	}
	return &score, nil
}

// Save 新增或更新曲谱，返回主键
func Save(score *entity.Score) (int64, error) {
	if score.ID > 0 {
		const q = `UPDATE score SET title = ?, artist = ?, content = ?, updated_at = NOW()
			WHERE id = ? AND user_id = ? AND (? = '' OR SHA2(content,256) = ?)`
		res, err := db.DB.Exec(q, score.Title, score.Artist, score.Content, score.ID, score.UserID, score.Version, score.Version)
		if err != nil {
			return 0, err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			current, err := Detail(score.ID, score.UserID)
			if err != nil {
				return 0, err
			}
			if current.Content != score.Content {
				return 0, ErrConflict
			}
		}
		return score.ID, nil
	}

	const q = `INSERT INTO score (score_type, title, artist, content, user_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, NOW(), NOW())`
	res, err := db.DB.Exec(q, score.Type, score.Title, score.Artist, score.Content, score.UserID)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Delete 删除曲谱
func Delete(id int64, userID int64) error {
	const q = `DELETE FROM score WHERE id = ? AND user_id = ?`
	res, err := db.DB.Exec(q, id, userID)
	if err == nil {
		if n, _ := res.RowsAffected(); n == 0 {
			return sql.ErrNoRows
		}
	}
	return err
}
