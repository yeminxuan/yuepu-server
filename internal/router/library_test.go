package router

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"github.com/alicebob/miniredis/v2"
	"github.com/gin-gonic/gin"
	"music-score-server/config"
	"music-score-server/internal/dao"
	"music-score-server/internal/model/req"
	"music-score-server/internal/service"
	"music-score-server/pkg/db"
	"music-score-server/utils/token"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
)

// encryptPassword 按前端 JSEncrypt 的方式用服务端下发的公钥加密登录密码
func encryptPassword(t *testing.T, pemStr, pwd string) string {
	t.Helper()
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		t.Fatal("invalid public key")
	}
	pub, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	encrypted, err := rsa.EncryptPKCS1v15(rand.Reader, pub.(*rsa.PublicKey), []byte(pwd))
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(encrypted)
}

func TestPublicKeyAndLoginEncryption(t *testing.T) {
	r := gin.New()
	RegisterAuthRoute(r)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/get_public_key", nil))
	var key struct {
		Code int
		Data string
	}
	if err := json.Unmarshal(w.Body.Bytes(), &key); err != nil || key.Code != 200 || !strings.HasPrefix(key.Data, "-----BEGIN PUBLIC KEY-----") {
		t.Fatalf("public key unavailable: %s", w.Body.String())
	}
	login := func(pwd string) int {
		b, _ := json.Marshal(map[string]string{"username": "tester", "password": pwd, "deviceId": "test-device"})
		req := httptest.NewRequest("POST", "/auth/login", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var out struct{ Code int }
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return out.Code
	}
	if code := login("plain-password"); code != 400 {
		t.Fatalf("plain password should be rejected: %d", code)
	}
}

func TestRegisterRequiresToken(t *testing.T) {
	post := func(token string) (int, int) {
		r := gin.New()
		RegisterAuthRoute(r)
		w := httptest.NewRecorder()
		req := httptest.NewRequest("POST", "/auth/register", bytes.NewBufferString(`{"username":"a","password":"1"}`))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("X-Register-Token", token)
		}
		r.ServeHTTP(w, req)
		var out struct{ Code int }
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out.Code
	}
	config.AppConfig.RegisterToken = ""
	defer func() { config.AppConfig.RegisterToken = "" }()
	if status, _ := post(""); status != 404 {
		t.Fatalf("register should be absent without token: %d", status)
	}
	config.AppConfig.RegisterToken = "op-token"
	if status, _ := post(""); status != 404 {
		t.Fatalf("register should hide on missing token: %d", status)
	}
	if status, _ := post("wrong"); status != 404 {
		t.Fatalf("register should hide on wrong token: %d", status)
	}
	if _, code := post("op-token"); code != 400 {
		t.Fatalf("register should reject invalid credentials: %d", code)
	}
}

func TestLibrary(t *testing.T) {
	if os.Getenv("TEST_MYSQL") != "1" {
		t.Skip("set TEST_MYSQL=1 after running cmd/initdb")
	}
	if err := config.LoadConfig(); err != nil {
		t.Fatal(err)
	}
	if err := db.InitMysql(config.GetConfig().Database.DSN); err != nil {
		t.Fatal(err)
	}
	defer db.DB.Close()
	if err := dao.InitSessions(miniredis.RunT(t).Addr(), "", "", 0); err != nil {
		t.Fatal(err)
	}
	defer dao.CloseSessions()
	token.Init(rand.Text(), 1)
	r := gin.New()
	RegisterAuthRoute(r)
	RegisterScoreRoute(r)
	type data = map[string]any
	call := func(path, auth string, body data, code int) any {
		method := "GET"
		if body != nil {
			method = "POST"
		}
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(method, "/"+path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if auth != "" {
			req.Header.Set("Authorization", "Bearer "+auth)
			req.Header.Set("X-Device-Id", "library-test-device")
		}
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		var out struct {
			Code int
			Data any
			Msg  string
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || out.Code != code {
			t.Fatalf("%s: got %d %s expected %d", path, out.Code, out.Msg, code)
		}
		return out.Data
	}
	credentials := func() data { return data{"username": "test_" + rand.Text()[:18], "password": rand.Text()} }
	a, b := credentials(), credentials()
	for _, user := range []data{a, b} {
		if err := service.Register(req.RegisterReq{Username: user["username"].(string), Password: user["password"].(string)}); err != nil {
			t.Fatal(err)
		}
		defer func() {
			for _, table := range []string{"fingering", "score", "mark_shortcut"} {
				if _, err := db.DB.Exec("DELETE FROM "+table+" WHERE user_id=(SELECT id FROM user WHERE username=?)", user["username"]); err != nil {
					t.Error(err)
				}
			}
			if _, err := db.DB.Exec("DELETE FROM user WHERE username=?", user["username"]); err != nil {
				t.Error(err)
			}
		}()
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest("GET", "/get_public_key", nil))
	var key struct{ Data string }
	if err := json.Unmarshal(w.Body.Bytes(), &key); err != nil || key.Data == "" {
		t.Fatal("public key unavailable")
	}
	publicKeyPEM := key.Data
	login := func(user data) string {
		return call("auth/login", "", data{"deviceId": "library-test-device", "username": user["username"], "password": encryptPassword(t, publicKeyPEM, user["password"].(string))}, 200).(data)["token"].(string)
	}
	x, y := login(a), login(b)
	if path := os.Getenv("TEST_SF2"); path != "" {
		checkSoundFont(t, r, path, x, y, call)
	}
	call("score/list", "", nil, 401)
	score := data{"title": "🎸练习", "type": "吉他谱", "content": `{"measures":[{"beats":[]}],"title":"🎸练习"}`}
	id := call("score/save", x, score, 200).(data)["id"].(float64)
	score["id"] = id
	score["title"] = "练习二"
	initial := call("score/detail?id="+strconv.Itoa(int(id)), x, nil, 200).(data)
	score["version"] = initial["version"].(string)
	score["content"] = `{"measures":[{"beats":[]}],"title":"练习二"}`
	call("score/save", x, score, 200)
	savedContent := score["content"]
	score["content"] = `{"title":"stale"}`
	call("score/save", x, score, 409)
	score["content"] = savedContent
	list := call("score/list", x, nil, 200).([]any)
	if len(list) != 1 || list[0].(data)["title"] != "练习二" {
		t.Fatal("update failed")
	}
	summary := list[0].(data)
	for _, field := range []string{"content", "version", "score"} {
		if _, ok := summary[field]; ok {
			t.Fatalf("list exposed %s", field)
		}
	}
	if summary["id"] != id {
		t.Fatal("wrong list id")
	}
	call("score/detail?id=invalid", x, nil, 400)
	call("score/detail", x, nil, 400)
	detail := "score/detail?id=" + strconv.Itoa(int(summary["id"].(float64)))
	if call(detail, x, nil, 200).(data)["content"] != score["content"] {
		t.Fatal("score mismatch")
	}
	call(detail, y, nil, 404)
	call("score/save", y, score, 404)
	call("score/delete", y, data{"id": id}, 404)
	for _, name := range []string{"CM7", "Cm7", "CM7"} {
		call("fingering/save", x, data{"name": name, "baseFret": 1, "frets": []int{-1, 3, 2, 0, 0, 0}}, 200)
	}
	call("fingering/save", x, data{"name": "C", "baseFret": 1, "frets": []int{25, 3, 2, 0, 0, 0}}, 400)
	if len(call("fingering/list", x, nil, 200).([]any)) != 2 || len(call("fingering/list", y, nil, 200).([]any)) != 0 {
		t.Fatal("shape isolation")
	}
	call("score/delete", x, data{"id": id}, 200)
	var remaining int
	if err := db.DB.Get(&remaining, "SELECT COUNT(*) FROM score_content WHERE score_id=?", id); err != nil || remaining != 0 {
		t.Fatalf("score content not removed: %d, %v", remaining, err)
	}
	call("auth/logout", x, data{}, 200)
	call("score/list", x, nil, 401)
	for i := 0; i < 5; i++ {
		call("auth/login", "", data{"username": a["username"], "password": encryptPassword(t, publicKeyPEM, "wrong")}, 401)
	}
	call("auth/login", "", data{"username": a["username"], "password": encryptPassword(t, publicKeyPEM, a["password"].(string))}, 401)
}
