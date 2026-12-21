package router

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"mime/multipart"
	"music-8-pu-server/internal/dao"
	"music-8-pu-server/internal/service"
	"music-8-pu-server/pkg/db"
	"net/http/httptest"
	"os"
	"testing"
)

// TEST_SF2 指向本地测试文件，在 TEST_MYSQL 集成测试中检查真实 Filer。
func checkSoundFont(t *testing.T, r *gin.Engine, path, owner, other string, call func(string, string, map[string]any, int) any) {
	t.Helper()
	file, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	if err = form.WriteField("presets", `[{"name":"Test","bank":1,"preset":25}]`); err != nil {
		t.Fatal(err)
	}
	part, err := form.CreateFormFile("file", "测试吉他.sf2")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = part.Write(file); err != nil {
		t.Fatal(err)
	}
	if err = form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "/api/sound-font/upload", &body)
	req.Header.Set("Authorization", "Bearer "+owner)
	req.Header.Set("Content-Type", form.FormDataContentType())
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	var out struct {
		Code int
		Data dao.SoundFont
	}
	if json.Unmarshal(w.Body.Bytes(), &out) != nil || out.Code != 200 {
		t.Fatal(w.Body.String())
	}
	id := out.Data.ID
	defer func() {
		if err := service.RemoveFontFile(context.Background(), id, service.FontURL(id)); err != nil {
			t.Error(err)
		}
		if _, err := db.DB.Exec("DELETE FROM sound_font WHERE id=?", id); err != nil {
			t.Error(err)
		}
	}()
	var url string
	if err = db.DB.Get(&url, "SELECT url FROM sound_font WHERE id=?", id); err != nil || url != service.FontURL(id) {
		t.Fatal("wrong URL", err)
	}
	if len(call("sound-font/list", owner, nil, 200).([]any)) != 1 || len(call("sound-font/list", other, nil, 200).([]any)) != 0 {
		t.Fatal("wrong owner")
	}
	route := "sound-font/file?id=" + id
	call(route, "", nil, 401)
	call(route, other, nil, 404)
	call("sound-font/delete", other, map[string]any{"id": id}, 404)
	req = httptest.NewRequest("GET", "/api/"+route, nil)
	req.Header.Set("Authorization", "Bearer "+owner)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if !bytes.Equal(w.Body.Bytes(), file) {
		t.Fatalf("download mismatch: expected %d got %d", len(file), w.Body.Len())
	}
	call("sound-font/delete", owner, map[string]any{"id": id}, 200)
	call(route, owner, nil, 404)
	t.Logf("Verified MySQL address, account isolation, %d-byte SeaweedFS round-trip and deletion", len(file))
}
