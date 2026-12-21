package service

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"music-8-pu-server/internal/dao"
)

const MaxFontSize = 256 << 20

func FontURL(id string) string {
	base := strings.TrimRight(os.Getenv("SEAWEEDFS_FILER_URL"), "/")
	if base == "" {
		base = "http://127.0.0.1:8888"
	}
	return base + "/music_score/sound_fonts/" + id + ".sf2"
}

// ValidateFont 校验 RIFF 类型和声明长度，再将文件指针复位，确保上传包含文件头。
func ValidateFont(file io.ReadSeeker, size int64) error {
	var header [12]byte
	if _, err := io.ReadFull(file, header[:]); err != nil || size <= 12 || size > MaxFontSize || string(header[:4]) != "RIFF" || string(header[8:]) != "sfbk" || int64(binary.LittleEndian.Uint32(header[4:8]))+8 != size {
		return errors.New("invalid sf2")
	}
	_, err := file.Seek(0, io.SeekStart)
	return err
}

var filer = &http.Client{
	Timeout:       10 * time.Minute,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// 只允许访问配置的 Filer 上由服务端分配的文件，禁止重定向。
func fontRequest(ctx context.Context, method, id, url string, body io.Reader, size int64) (*http.Response, error) {
	if url != FontURL(id) || !strings.HasPrefix(id, "sf2_") || strings.ContainsAny(id, "/\\?#%") {
		return nil, errors.New("invalid font address")
	}
	req, err := http.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.ContentLength = size
		req.Header.Set("Content-Type", "application/octet-stream")
	}
	resp, err := filer.Do(req)
	if err != nil {
		return nil, err
	}
	if (resp.StatusCode < 200 || resp.StatusCode >= 300) && !(method == http.MethodDelete && resp.StatusCode == 404) {
		resp.Body.Close()
		return nil, fmt.Errorf("filer status %d", resp.StatusCode)
	}
	return resp, nil
}

func RemoveFontFile(ctx context.Context, id, url string) error {
	resp, err := fontRequest(ctx, http.MethodDelete, id, url, nil, 0)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// OpenFont 使用数据库中记录的地址流式读取，客户端不需要直接访问 Filer。
func OpenFont(ctx context.Context, font dao.SoundFont) (*http.Response, error) {
	return fontRequest(ctx, http.MethodGet, font.ID, font.URL, nil, 0)
}

type fontPreset struct {
	Bank   int    `json:"bank"`
	Preset int    `json:"preset"`
	Name   string `json:"name"`
}

// ParseFontPresets 只保留列表和切换预设需要的字段，限制元数据大小。
func ParseFontPresets(raw string) (json.RawMessage, error) {
	const maxMetadataBytes = 1 << 20
	var presets []fontPreset
	if len(raw) > maxMetadataBytes || json.Unmarshal([]byte(raw), &presets) != nil || len(presets) == 0 {
		return nil, errors.New("缺少音色预设")
	}
	for _, p := range presets {
		if p.Bank < 0 || p.Bank > 65535 || p.Preset < 0 || p.Preset > 127 || len(p.Name) > 255 {
			return nil, errors.New("无效的音色预设")
		}
	}
	return json.Marshal(presets)
}

var ErrFontUpload = errors.New("SeaweedFS 上传失败")

// SaveFont 以随机编号生成文件地址，避免同名文件互相覆盖。
func SaveFont(ctx context.Context, owner int64, name string, size int64, presets json.RawMessage, file io.Reader) (dao.SoundFont, error) {
	id := "sf2_" + rand.Text()
	font := dao.SoundFont{
		ID:      id,
		Name:    name,
		Size:    size,
		URL:     FontURL(id),
		Presets: presets,
	}
	resp, err := fontRequest(ctx, http.MethodPut, id, font.URL, io.LimitReader(file, size), size)
	if err != nil {
		log.Printf("upload soundfont: %v", err)
		return dao.SoundFont{}, ErrFontUpload
	}
	resp.Body.Close()
	if err := dao.InsertFont(ctx, owner, font); err != nil {
		// MySQL 与 Filer 无法共享事务。请求可能已取消，清理必须使用独立的超时。
		cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if cleanupErr := RemoveFontFile(cleanup, id, font.URL); cleanupErr != nil {
			log.Printf("cleanup soundfont %s: %v", id, cleanupErr)
		}
		return dao.SoundFont{}, err
	}
	return font, nil
}
