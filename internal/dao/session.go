package dao

import (
	"context"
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

func sessionKey(id int64) string { return "music_score:session:" + strconv.FormatInt(id, 10) }

// 每个账号只保留最新令牌摘要。写入与过期时间由一条命令完成。
func SaveSession(ctx context.Context, id int64, digest string, expires time.Time) error {
	if !expires.After(time.Now()) {
		return errors.New("session already expired")
	}
	return sessions.SetArgs(ctx, sessionKey(id), digest, redis.SetArgs{ExpireAt: expires}).Err()
}

// 原子校验摘要和剩余有效期，拒绝缺少过期时间的异常记录。
var checkSession = redis.NewScript(`
if redis.call('GET', KEYS[1]) == ARGV[1] and redis.call('PTTL', KEYS[1]) > 0 then
 return 1
end
return 0`)

func ActiveSession(ctx context.Context, id int64, digest string) (bool, error) {
	result, err := checkSession.Run(ctx, sessions, []string{sessionKey(id)}, digest).Int()
	return result == 1, err
}

// 避免旧请求在重新登录后删除新会话。
var deleteSession = redis.NewScript(`
if redis.call('GET', KEYS[1]) == ARGV[1] then
 return redis.call('DEL', KEYS[1])
end
return 0`)

func Logout(ctx context.Context, id int64, digest string) error {
	return deleteSession.Run(ctx, sessions, []string{sessionKey(id)}, digest).Err()
}
