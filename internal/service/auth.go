package service

import (
	"context"
	"database/sql"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"music-score-server/internal/dao"
	"music-score-server/internal/model/req"
	"music-score-server/pkg/db"
	"music-score-server/utils/token"
	"regexp"
	"time"
)

type Session struct {
	Username  string    `json:"username"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expiresAt"`
}

var ErrSession = errors.New("登录服务暂不可用")
var ErrLogin = errors.New("账号或密码错误")
var ErrLocked = errors.New("连续输错五次，账号已锁定，请稍后再试")
var ErrFormat = errors.New("用户名需为 3–32 个汉字、字母、数字或下划线，密码需至少 8 个字符且不超过 72 字节")
var usernamePattern = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9_]{3,32}$`)

func Register(r req.LoginReq) error {
	if !usernamePattern.MatchString(r.Username) || len([]rune(r.Password)) < 8 || len(r.Password) > 72 {
		return ErrFormat
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(r.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return dao.Register(r.Username, string(hash))
}
func Login(ctx context.Context, r req.LoginReq) (*Session, error) {
	tx, err := db.GetTx()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	user, err := dao.LockedUser(tx, r.Username)
	if err == sql.ErrNoRows {
		return nil, ErrLogin
	}
	if err != nil {
		return nil, err
	}
	if user.LockTime != nil && user.LockTime.After(time.Now()) {
		return nil, ErrLocked
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(r.Password)) != nil {
		mistakes := user.MistakeNum + 1
		var until *time.Time
		failure := ErrLogin
		if mistakes >= 5 {
			t := time.Now().Add(30 * time.Minute)
			until = &t
			mistakes = 0
			failure = ErrLocked
		}
		if err = dao.UpdateLogin(tx, user.ID, mistakes, until); err != nil {
			return nil, err
		}
		if err = tx.Commit(); err != nil {
			return nil, err
		}
		return nil, failure
	}
	signed, expires := token.CreateToken(user.ID, user.Username)
	if signed == "" {
		return nil, errors.New("sign failed")
	}
	digest := token.Digest(signed)
	if err = dao.UpdateLogin(tx, user.ID, 0, nil); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}
	if err = dao.SaveSession(ctx, user.ID, digest, expires); err != nil {
		return nil, ErrSession
	}
	return &Session{user.Username, signed, expires}, nil
}
