package middleware

import (
	"context"
	"crypto/rand"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"music-score-server/internal/dao"
	"music-score-server/utils/token"
)

func TestRedisAuthentication(t *testing.T) {
	r := miniredis.RunT(t)
	if err := dao.InitSessions(r.Addr(), "", "", 0); err != nil {
		t.Fatal(err)
	}
	defer dao.CloseSessions()
	token.Init(rand.Text(), 1)
	router := gin.New()
	router.GET("/", TokenAuth, func(c *gin.Context) { c.Status(204) })
	check := func(s string, want int) {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set("Authorization", "Bearer "+s)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("got %d, want %d", w.Code, want)
		}
	}
	ctx := context.Background()
	login := func() string {
		s, exp := token.CreateToken(42, "test")
		if err := dao.SaveSession(ctx, 42, token.Digest(s), exp); err != nil {
			t.Fatal(err)
		}
		return s
	}
	old := login()
	key := "music_score:session:42"
	if ttl := r.TTL(key); ttl < 59*time.Minute || ttl > time.Hour {
		t.Fatal(ttl)
	}
	check(old, 204)
	check(old+"bad", 401)
	current := login()
	check(old, 401)
	if err := dao.Logout(ctx, 42, token.Digest(old)); err != nil {
		t.Fatal(err)
	}
	check(current, 204)
	if err := dao.Logout(ctx, 42, token.Digest(current)); err != nil {
		t.Fatal(err)
	}
	check(current, 401)
	current = login()
	r.FastForward(61 * time.Minute)
	check(current, 401)
	r.Set(key, token.Digest(current))
	check(current, 401)
	r.Close()
	check(current, 503)
}
