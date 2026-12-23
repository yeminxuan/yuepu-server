package dao

import (
	"database/sql"
	"errors"
	"music-score-server/internal/model/entity"
	"music-score-server/pkg/db"
)

var ErrConflict = errors.New("曲谱已在其他位置修改")

// List 查询当前用户的曲谱列表（不返回 content）
func List(userID int64) ([]entity.ScoreSummary, error) {
	const q = `SELECT id, score_type, title, artist, user_id, created_at, updated_at
		FROM score WHERE user_id = ? ORDER BY updated_at DESC`
	list := make([]entity.ScoreSummary, 0)
	if err := db.DB.Select(&list, q, userID); err != nil {
		return nil, err
	}
	return list, nil
}

// Detail 查询单条曲谱
func Detail(id int64, userID int64) (*entity.Score, error) {
	const q = `SELECT s.id, s.score_type, s.title, s.artist, c.content, c.version, s.user_id, s.created_at, s.updated_at
		FROM score s JOIN score_content c ON c.score_id = s.id WHERE s.id = ? AND s.user_id = ?`
	var score entity.Score
	if err := db.DB.Get(&score, q, id, userID); err != nil {
		return nil, err
	}
	return &score, nil
}

// Save 在同一事务保存列表信息与正文，避免出现只有标题的曲谱。
func Save(score *entity.Score) (int64, error) {
	tx, err := db.GetTx()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	id := score.ID
	if id > 0 {
		// 锁定当前用户的曲谱和正文，版本检查与后续写入之间不能插入其他保存。
		var version string
		err = tx.Get(&version, `SELECT c.version FROM score s
			JOIN score_content c ON c.score_id=s.id
			WHERE s.id=? AND s.user_id=? FOR UPDATE`, id, score.UserID)
		if err != nil {
			return 0, err
		}
		if score.Version != "" && score.Version != version {
			// 同一保存请求重试时允许返回成功，不用过期的标题覆盖新值。
			if entity.ScoreVersion(score.Content) == version {
				return id, nil
			}
			return 0, ErrConflict
		}
		_, err = tx.Exec("UPDATE score SET title=?, artist=?, updated_at=NOW() WHERE id=? AND user_id=?",
			score.Title, score.Artist, id, score.UserID)
		if err != nil {
			return 0, err
		}
		_, err = tx.Exec("UPDATE score_content SET content=? WHERE score_id=?", score.Content, id)
	} else {
		res, insertErr := tx.Exec("INSERT INTO score (score_type,title,artist,user_id) VALUES (?,?,?,?)",
			score.Type, score.Title, score.Artist, score.UserID)
		if insertErr != nil {
			return 0, insertErr
		}
		id, err = res.LastInsertId()
		if err != nil {
			return 0, err
		}
		_, err = tx.Exec("INSERT INTO score_content (score_id,content) VALUES (?,?)", id, score.Content)
	}
	if err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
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
