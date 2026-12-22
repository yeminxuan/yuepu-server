package router

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"mime/multipart"
	"music-score-server/internal/dao"
	"music-score-server/internal/service"
	"music-score-server/internal/sf2"
	"music-score-server/pkg/db"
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

	if err = form.WriteField("name", "  西班牙古典吉他  "); err != nil {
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
	if out.Data.Name != "西班牙古典吉他" {
		t.Fatal("display name was not saved")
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
	var presets []sf2.Preset
	if err := json.Unmarshal(out.Data.Presets, &presets); err != nil || len(presets) == 0 {
		t.Fatal("missing server presets")
	}
	p := presets[0]
	query := fmt.Sprintf("?id=%s&bank=%d&preset=%d", id, p.Bank, p.Preset)
	programRoute := "sound-font/program" + query
	sampleRoute := "sound-font/sample" + query + "&sample=0"
	call(programRoute, other, nil, 404)
	call(sampleRoute, other, nil, 404)
	call(sampleRoute, "", nil, 401)
	call("sound-font/sample"+query+"&sample=-1", owner, nil, 400)
	zones, err := dao.ProgramZones(context.Background(), id, p.Bank, p.Preset)
	if err != nil || len(zones) == 0 {
		t.Fatal("upload did not build index", err)
	}
	if _, err = db.DB.Exec("DELETE FROM sound_font_program WHERE font_id=?", id); err != nil {
		t.Fatal(err)
	}
	// 模拟升级前上传的音色，第一次访问应补建索引。
	if len(call(programRoute, owner, nil, 200).([]any)) != len(zones) {
		t.Fatal("legacy index mismatch")
	}
	req = httptest.NewRequest("GET", "/api/"+sampleRoute, nil)
	req.Header.Set("Authorization", "Bearer "+owner)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	wav := w.Body.Bytes()
	z := zones[0]
	if len(wav) < 44 || string(wav[:4]) != "RIFF" || int(binary.LittleEndian.Uint32(wav[24:])) != z.Rate || !bytes.Equal(wav[44:], file[z.Start:z.End]) {
		t.Fatalf("invalid sample %d: %.120q", len(wav), wav)
	}
	t.Logf("verified server index, migration and %d-byte WAV from %d-byte file", len(wav), len(file))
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
	if exists, err := dao.HasPrograms(context.Background(), id); exists || err != nil {
		t.Fatal("index not cleaned up", err)
	}
	t.Logf("Verified MySQL address, account isolation, %d-byte SeaweedFS round-trip and deletion", len(file))
}
