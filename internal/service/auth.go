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
	"strings"
	"time"
	"unicode/utf8"
)

type Session struct {
	Username   string    `json:"username"`
	Token      string    `json:"token"`
	ExpiresAt  time.Time `json:"expiresAt"`
	DeviceId   string    `json:"deviceId"`
	DeviceName string    `json:"deviceName"`
}

var ErrSession = errors.New("登录服务暂不可用")
var ErrLogin = errors.New("账号或密码错误")
var ErrLocked = errors.New("连续输错五次，账号已锁定，请稍后再试")
var ErrFormat = errors.New("用户名需为 3–32 个汉字、字母、数字或下划线，密码需至少 8 个字符且不超过 72 字节")
var ErrDeviceRequired = errors.New("缺少设备标识")
var ErrDeviceFormat = errors.New("设备标识格式不正确")
var usernamePattern = regexp.MustCompile(`^[\p{Han}a-zA-Z0-9_]{3,32}$`)
var deviceIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// DeviceLimitError 设备数量达到上限且未指定要挤出的设备
type DeviceLimitError struct {
	Devices []dao.DeviceSession
}

func (e *DeviceLimitError) Error() string {
	return "登录设备已达上限，请选择要退出的设备"
}

func Register(r req.RegisterReq) error {
	if !usernamePattern.MatchString(r.Username) || len([]rune(r.Password)) < 8 || len(r.Password) > 72 {
		return ErrFormat
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(r.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return dao.Register(r.Username, r.Username, "", 0, string(hash))
}

// normalizeDevice 校验并规整设备标识与展示名
func normalizeDevice(r req.LoginReq) (string, string, error) {
	deviceID := strings.TrimSpace(r.DeviceId)
	if deviceID == "" {
		return "", "", ErrDeviceRequired
	}
	if !deviceIDPattern.MatchString(deviceID) {
		return "", "", ErrDeviceFormat
	}
	name := strings.TrimSpace(r.DeviceName)
	if name == "" {
		name = "未知设备"
	}
	if utf8.RuneCountInString(name) > 64 {
		name = string([]rune(name)[:64])
	}
	return deviceID, name, nil
}

func Login(ctx context.Context, r req.LoginReq, ip string) (*Session, error) {
	deviceID, deviceName, err := normalizeDevice(r)
	if err != nil {
		return nil, err
	}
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
	if err = dao.UpdateLogin(tx, user.ID, 0, nil); err != nil {
		return nil, err
	}
	if err = tx.Commit(); err != nil {
		return nil, err
	}

	// 设备上限：先移除用户勾选要挤出的设备；否则本机上已有的设备可续登，新设备需用户选择
	devices, err := dao.ListDevices(ctx, user.ID)
	if err != nil {
		return nil, ErrSession
	}
	kicks := make([]string, 0, len(r.KickDeviceIds))
	for _, id := range r.KickDeviceIds {
		if id = strings.TrimSpace(id); id != "" && id != deviceID {
			kicks = append(kicks, id)
		}
	}
	if len(kicks) == 0 && !hasDevice(devices, deviceID) && len(devices) >= token.MaxDevices {
		return nil, &DeviceLimitError{Devices: devices}
	}
	for _, id := range kicks {
		if err = dao.RemoveDevice(ctx, user.ID, id); err != nil {
			return nil, ErrSession
		}
	}

	ttl := token.TokenTTL()
	if r.Remember {
		ttl = token.RememberTTL
	}
	signed, expires := token.CreateTokenWithTTL(user.ID, user.Username, ttl)
	if signed == "" {
		return nil, errors.New("sign failed")
	}
	if err = dao.SaveSession(ctx, user.ID, deviceID, deviceName, ip, token.Digest(signed), expires); err != nil {
		return nil, ErrSession
	}
	return &Session{Username: user.Username, Token: signed, ExpiresAt: expires, DeviceId: deviceID, DeviceName: deviceName}, nil
}

func hasDevice(devices []dao.DeviceSession, deviceID string) bool {
	for _, d := range devices {
		if d.DeviceID == deviceID {
			return true
		}
	}
	return false
}

// Refresh 剩余有效期不足 6 小时时签发新令牌并续期会话，否则原样返回当前令牌
func Refresh(ctx context.Context, userID int64, username, deviceID string, expiresAt time.Time, currentToken string) (string, error) {
	if !token.NeedRefresh(expiresAt) {
		return currentToken, nil
	}
	signed, expires := token.CreateTokenWithTTL(userID, username, token.TokenTTL())
	if signed == "" {
		return "", errors.New("sign failed")
	}
	if err := dao.RenewSession(ctx, userID, deviceID, token.Digest(signed), expires); err != nil {
		return "", ErrSession
	}
	return signed, nil
}
