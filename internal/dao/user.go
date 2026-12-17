package dao

import (
	"database/sql"
	"github.com/jmoiron/sqlx"
	"music-8-pu-server/internal/model/entity"
	"music-8-pu-server/pkg/db"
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
func UpdateLogin(tx *sqlx.Tx, id int64, mistakes int, until *time.Time, digest *string) error {
	_, err := tx.Exec("UPDATE user SET mistake_num=?,lock_time=?,token=COALESCE(?,token) WHERE id=?", mistakes, until, digest, id)
	return err
}
func ActiveSession(username, digest string) (bool, error) {
	var id int64
	err := db.DB.Get(&id, "SELECT id FROM user WHERE username=? AND token=?", username, digest)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return err == nil, err
}
func Logout(username, digest string) error {
	_, err := db.DB.Exec("UPDATE user SET token=NULL WHERE username=? AND token=?", username, digest)
	return err
}
