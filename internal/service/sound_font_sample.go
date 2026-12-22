package service

import (
	"context"
	"database/sql"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"

	"golang.org/x/sync/singleflight"
	"music-score-server/internal/dao"
	"music-score-server/internal/sf2"
)

var indexing singleflight.Group

// 历史音色首次打开时补建索引，同时打开同一文件的请求共享一次读取。
func ProgramZones(ctx context.Context, font dao.SoundFont, bank, program int) ([]sf2.Zone, error) {
	zones, err := dao.ProgramZones(ctx, font.ID, bank, program)
	if !errors.Is(err, sql.ErrNoRows) {
		return zones, err
	}
	_, err, _ = indexing.Do(font.ID, func() (any, error) {
		indexed, err := dao.HasPrograms(ctx, font.ID)
		if err != nil || indexed {
			return nil, err
		}
		resp, err := OpenFont(ctx, font)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		temp, err := os.CreateTemp("", "sf2-index-*")
		if err != nil {
			return nil, err
		}
		defer os.Remove(temp.Name())
		defer temp.Close()
		if _, err = io.CopyN(temp, resp.Body, font.Size); err != nil {
			return nil, err
		}
		programs, err := sf2.Parse(temp, font.Size)
		if err != nil {
			return nil, err
		}
		return nil, dao.StorePrograms(ctx, 0, font, programs, true)
	})
	if err != nil {
		return nil, err
	}
	return dao.ProgramZones(ctx, font.ID, bank, program)
}

// 使用服务端索引中的范围读取单声道 PCM，不能将客户端传来的字节位置直接转给 Filer。
func OpenSample(ctx context.Context, font dao.SoundFont, z sf2.Zone) (io.ReadCloser, error) {
	if z.Start < 0 || z.End <= z.Start || z.End > font.Size {
		return nil, errors.New("invalid sample bounds")
	}
	interval := fmt.Sprintf("bytes=%d-%d", z.Start, z.End-1)
	resp, err := fontRequest(ctx, http.MethodGet, font.ID, font.URL, nil, 0, interval)
	if err != nil {
		return nil, err
	}
	expected := fmt.Sprintf("bytes %d-%d/%d", z.Start, z.End-1, font.Size)
	if resp.StatusCode != http.StatusPartialContent || resp.Header.Get("Content-Range") != expected {
		resp.Body.Close()
		return nil, errors.New("invalid filer range response")
	}
	return resp.Body, nil
}

// WAV 头使用原始采样率。采样数据保留在 SF2 内，不为共享样本重复存储。
func WAVHeader(z sf2.Zone) []byte {
	h := make([]byte, 44)
	copy(h, "RIFF")
	put := binary.LittleEndian.PutUint32
	size := uint32(z.End - z.Start)
	put(h[4:], size+36)
	copy(h[8:], "WAVEfmt ")
	put(h[16:], 16)
	h[20] = 1
	h[22] = 1
	put(h[24:], uint32(z.Rate))
	put(h[28:], uint32(z.Rate*2))
	h[32] = 2
	h[34] = 16
	copy(h[36:], "data")
	put(h[40:], size)
	return h
}
