package entity

import "time"

type User struct {
	ID                 int64      `db:"id" json:"id"`
	Username           string     `db:"username" json:"username"`
	Name               string     `db:"name" json:"name"`
	Password           string     `db:"password" json:"-"`
	LockTime           *time.Time `db:"lock_time" json:"-"`
	MistakeNum         int        `db:"mistake_num" json:"-"`
	Token              *string    `db:"token" json:"-"`
	Telephone          string     `db:"telephone" json:"-"`
	RoleLevel          int        `db:"role_level" json:"-"`
	Site, Pages, Realm []byte     `json:"-"`
}
