package dao

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var sessions *redis.Client

func InitSessions(addr, username, password string, db int) error {
	client := redis.NewClient(&redis.Options{Addr: addr, Username: username, Password: password, DB: db, DialTimeout: 2 * time.Second, ReadTimeout: 2 * time.Second, WriteTimeout: 2 * time.Second, MaxRetries: -1, ContextTimeoutEnabled: true})
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		return err
	}
	sessions = client
	return nil
}

func CloseSessions() { sessions.Close() }

const sessionPrefix = "music_score:session:"

// SessionRecord Redis 中保存的单设备会话内容
type SessionRecord struct {
	Digest  string `json:"digest"`
	Device  string `json:"device"`
	IP      string `json:"ip"`
	LoginAt int64  `json:"loginAt"`
}

// DeviceSession 设备列表项，用于登录冲突时让用户选择挤出哪台设备
type DeviceSession struct {
	DeviceID string `json:"deviceId"`
	Device   string `json:"device"`
	IP       string `json:"ip"`
	LoginAt  int64  `json:"loginAt"`
}

// sessionKey 按账号 + 设备维度存会话，同一账号不同设备互不影响
func sessionKey(id int64, deviceID string) string {
	return sessionPrefix + strconv.FormatInt(id, 10) + ":" + deviceID
}

// deviceSetKey 账号下的设备集合，用于统计在线设备数量
func deviceSetKey(id int64) string {
	return "music_score:sessions:" + strconv.FormatInt(id, 10)
}

// SaveSession 写入某台设备的会话，过期时间与令牌一致
func SaveSession(ctx context.Context, id int64, deviceID, device, ip, digest string, expires time.Time) error {
	if !expires.After(time.Now()) {
		return errors.New("session already expired")
	}
	record, err := json.Marshal(SessionRecord{Digest: digest, Device: device, IP: ip, LoginAt: time.Now().Unix()})
	if err != nil {
		return err
	}
	pipe := sessions.TxPipeline()
	pipe.SetArgs(ctx, sessionKey(id, deviceID), record, redis.SetArgs{ExpireAt: expires})
	pipe.SAdd(ctx, deviceSetKey(id), deviceID)
	if _, err = pipe.Exec(ctx); err != nil {
		return err
	}
	return nil
}

// ActiveSession 校验该设备下的令牌摘要是否仍有效，缺少过期时间的异常记录一律拒绝
func ActiveSession(ctx context.Context, id int64, deviceID, digest string) (bool, error) {
	key := sessionKey(id, deviceID)
	raw, err := sessions.Get(ctx, key).Result()
	if err == redis.Nil {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var record SessionRecord
	if json.Unmarshal([]byte(raw), &record) != nil {
		return false, nil
	}
	if record.Digest != digest {
		return false, nil
	}
	ttl, err := sessions.PTTL(ctx, key).Result()
	if err != nil {
		return false, err
	}
	return ttl > 0, nil
}

// RenewSession 续期：替换令牌摘要并延长过期时间，保留设备名、IP 与首次登录时间
func RenewSession(ctx context.Context, id int64, deviceID, digest string, expires time.Time) error {
	if !expires.After(time.Now()) {
		return errors.New("session already expired")
	}
	key := sessionKey(id, deviceID)
	record := SessionRecord{Digest: digest, Device: "未知设备", LoginAt: time.Now().Unix()}
	if raw, err := sessions.Get(ctx, key).Result(); err == nil {
		var old SessionRecord
		if json.Unmarshal([]byte(raw), &old) == nil {
			record.Device = old.Device
			record.IP = old.IP
			record.LoginAt = old.LoginAt
		}
	}
	pipe := sessions.TxPipeline()
	pipe.SetArgs(ctx, key, record, redis.SetArgs{ExpireAt: expires})
	pipe.SAdd(ctx, deviceSetKey(id), deviceID)
	_, err := pipe.Exec(ctx)
	return err
}

// ListDevices 列出账号当前在线的设备，顺带清理已过期的残留记录
func ListDevices(ctx context.Context, id int64) ([]DeviceSession, error) {
	deviceIDs, err := sessions.SMembers(ctx, deviceSetKey(id)).Result()
	if err != nil {
		return nil, err
	}
	devices := make([]DeviceSession, 0, len(deviceIDs))
	stale := make([]interface{}, 0)
	for _, deviceID := range deviceIDs {
		raw, err := sessions.Get(ctx, sessionKey(id, deviceID)).Result()
		if err == redis.Nil {
			stale = append(stale, deviceID)
			continue
		}
		if err != nil {
			return nil, err
		}
		var record SessionRecord
		if json.Unmarshal([]byte(raw), &record) != nil {
			stale = append(stale, deviceID)
			continue
		}
		devices = append(devices, DeviceSession{DeviceID: deviceID, Device: record.Device, IP: record.IP, LoginAt: record.LoginAt})
	}
	if len(stale) > 0 {
		sessions.SRem(ctx, deviceSetKey(id), stale...)
	}
	return devices, nil
}

// RemoveDevice 删除指定设备的会话，用于挤出设备与登出
func RemoveDevice(ctx context.Context, id int64, deviceID string) error {
	pipe := sessions.TxPipeline()
	pipe.Del(ctx, sessionKey(id, deviceID))
	pipe.SRem(ctx, deviceSetKey(id), deviceID)
	_, err := pipe.Exec(ctx)
	return err
}

// Logout 仅删除与当前令牌匹配的会话，避免旧请求删掉重新登录后的新会话
func Logout(ctx context.Context, id int64, deviceID, digest string) error {
	key := sessionKey(id, deviceID)
	raw, err := sessions.Get(ctx, key).Result()
	if err == redis.Nil {
		return nil
	}
	if err != nil {
		return err
	}
	var record SessionRecord
	if json.Unmarshal([]byte(raw), &record) != nil || record.Digest != digest {
		return nil
	}
	return RemoveDevice(ctx, id, deviceID)
}
