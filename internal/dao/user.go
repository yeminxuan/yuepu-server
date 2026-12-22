package dao

import (
	"github.com/jmoiron/sqlx"
	"music-score-server/internal/model/entity"
	"music-score-server/pkg/db"
	"time"
)

func Register(username, hash string) error {
	_, err := db.DB.Exec("INSERT INTO user(username,name,password) VALUES(?,?,?)", username, username, hash)
	return err
}
func LockedUser(tx *sqlx.Tx, username string) (entity.User, error) {
	var user entity.User
	err := tx.Get(&user, "SELECT id,username,name,password,lock_time,mistake_num FROM user WHERE username=? FOR UPDATE", username)
	return user, err
}
func UpdateLogin(tx *sqlx.Tx, id int64, mistakes int, until *time.Time) error {
	_, err := tx.Exec("UPDATE user SET mistake_num=?,lock_time=? WHERE id=?", mistakes, until, id)
	return err
}
