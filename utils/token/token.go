package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// MyCustomClaims 令牌载荷
type MyCustomClaims struct {
	UserID    int64     `json:"user_id"`
	Username  string    `json:"username"`
	ExpiresAt time.Time `json:"expires_at"`
	jwt.RegisteredClaims
}

var (
	secret      = []byte(nil)
	expireHours = 24
)

// Init 由 main 在读取配置后调用
func Init(s string, hours int) {
	if s != "" {
		secret = []byte(s)
	}
	if hours > 0 {
		expireHours = hours
	}
}

// CreateToken 创建token，返回token字符串和过期时间
func CreateToken(userID int64, username string) (string, time.Time) {
	expiresAt := time.Now().Truncate(time.Second).Add(time.Duration(expireHours) * time.Hour)

	t := jwt.New(jwt.SigningMethodHS256)
	claims := t.Claims.(jwt.MapClaims)
	claims["jti"] = rand.Text()
	claims["user_id"] = userID
	claims["username"] = username
	claims["expires_at"] = expiresAt
	claims["exp"] = expiresAt.Unix()

	signed, err := t.SignedString(secret)
	if err != nil {
		return "", expiresAt
	}
	return signed, expiresAt
}

// VerifyJwtToken 验证token
func VerifyJwtToken(resolveToken string) (bool, *MyCustomClaims) {
	if resolveToken == "" {
		return false, nil
	}
	t, err := jwt.ParseWithClaims(resolveToken, &MyCustomClaims{}, func(t *jwt.Token) (interface{}, error) {
		if t.Method != jwt.SigningMethodHS256 {
			return nil, errors.New("unexpected signing method")
		}
		return secret, nil
	}, jwt.WithExpirationRequired())
	if err != nil || !t.Valid {
		return false, nil
	}
	claims, ok := t.Claims.(*MyCustomClaims)
	if !ok {
		return false, nil
	}
	if claims.UserID > 0 && claims.Username != "" && claims.ExpiresAt.Unix() > time.Now().Unix() {
		return true, claims
	}
	return false, claims
}

func Digest(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
