package controller

import (
	"bytes"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"music-score-server/internal/dao"
	"music-score-server/internal/service"
	"music-score-server/internal/sf2"
	"music-score-server/pkg/response"
)

func ownedProgram(c *gin.Context) (dao.SoundFont, []sf2.Zone, bool) {
	font, ok := ownedFont(c, c.Query("id"))
	if !ok {
		return font, nil, false
	}
	bank, e1 := strconv.ParseUint(c.Query("bank"), 10, 16)
	preset, e2 := strconv.ParseUint(c.Query("preset"), 10, 7)
	if e1 != nil || e2 != nil {
		response.Fail(c, 400, "无效的预设编号")
		return font, nil, false
	}
	zones, err := service.ProgramZones(c.Request.Context(), font, int(bank), int(preset))
	if err != nil {
		response.Fail(c, 500, "预设不可用，请检查音色文件")
		return font, nil, false
	}
	return font, zones, true
}

// 分区可能共用同一段 PCM。对外只提供首个引用它的分区编号，隐藏内部文件位置。
func (SoundFontController) Program(c *gin.Context) {
	_, zones, ok := ownedProgram(c)
	if !ok {
		return
	}
	ids := map[[3]int64]int{}
	result := make([]gin.H, 0, len(zones))
	for i, z := range zones {
		key := [3]int64{z.Start, z.End, int64(z.Rate)}
		id, found := ids[key]
		if !found {
			id = i
			ids[key] = id
		}
		result = append(result, gin.H{"sample": id, "keys": z.Keys, "velocity": z.Velocity, "rate": z.Rate, "loop": z.Loop, "root": z.Root, "tune": z.Tune, "scale": z.Scale})
	}
	response.Success(c, result)
}

func (SoundFontController) Sample(c *gin.Context) {
	font, zones, ok := ownedProgram(c)
	if !ok {
		return
	}
	i, err := strconv.Atoi(c.Query("sample"))
	if err != nil || i < 0 || i >= len(zones) {
		response.Fail(c, 400, "无效的采样编号")
		return
	}
	z := zones[i]
	file, err := service.OpenSample(c.Request.Context(), font, z)
	if err != nil {
		response.Fail(c, 502, "读取音色采样失败")
		return
	}
	defer file.Close()
	size := z.End - z.Start
	data := io.MultiReader(bytes.NewReader(service.WAVHeader(z)), io.LimitReader(file, size))
	c.DataFromReader(http.StatusOK, size+44, "audio/wav", data, map[string]string{"Cache-Control": "private, max-age=3600", "X-Content-Type-Options": "nosniff"})
}
