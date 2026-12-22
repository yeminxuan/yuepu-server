package controller

import (
	"database/sql"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"music-score-server/internal/dao"
	"music-score-server/internal/middleware"
	"music-score-server/internal/service"
	"music-score-server/internal/sf2"
	"music-score-server/pkg/response"
)

// SoundFontController 管理当前账号的音色库，文件下载和删除统一校验归属。
type SoundFontController struct{}

const multipartOverhead = 2 << 20 // 为预设列表和表单边界预留 2 MiB

func (SoundFontController) List(c *gin.Context) {
	fonts, err := dao.ListFonts(c.Request.Context(), middleware.CurrentUserID(c))
	if err != nil {
		response.Fail(c, 500, "读取音色库失败")
		return
	}
	response.Success(c, fonts)
}

// Upload 限制整个表单的大小，超过内存阈值的文件由 multipart 暂存到磁盘。
func (SoundFontController) Upload(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, service.MaxFontSize+multipartOverhead)
	if err := c.Request.ParseMultipartForm(4 << 20); err != nil {
		response.Fail(c, 400, "请上传不超过 256 MB 的 SF2 文件")
		return
	}
	defer c.Request.MultipartForm.RemoveAll()
	// 展示名由用户指定。原文件名仅用于校验扩展名，不作为存储路径。
	name := strings.TrimSpace(c.PostForm("name"))
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 64 {
		response.Fail(c, 400, "请输入 1–64 个字符的音色名称")
		return
	}
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		response.Fail(c, 400, "缺少音色文件")
		return
	}
	defer file.Close()
	if !strings.EqualFold(filepath.Ext(header.Filename), ".sf2") || utf8.RuneCountInString(header.Filename) > 255 || service.ValidateFont(file, header.Size) != nil {
		response.Fail(c, 400, "无效的 SF2 文件")
		return
	}
	// 预设与偏移均从实际文件提取，不信任客户端提交的映射。
	programs, err := sf2.Parse(file, header.Size)
	if err != nil {
		response.Fail(c, 400, "无法解析 SF2 文件或没有可用采样")
		return
	}
	font, err := service.SaveFont(c.Request.Context(), middleware.CurrentUserID(c), name, header.Size, programs, file)
	if errors.Is(err, service.ErrFontUpload) {
		response.Fail(c, 502, "SeaweedFS 上传失败")
		return
	}
	if err != nil {
		response.Fail(c, 500, "音色地址保存失败")
		return
	}
	response.Success(c, font)
}

func ownedFont(c *gin.Context, id string) (dao.SoundFont, bool) {
	f, err := dao.FontForUser(c.Request.Context(), middleware.CurrentUserID(c), id)
	if errors.Is(err, sql.ErrNoRows) {
		response.Fail(c, 404, "音色不存在")
		return f, false
	}
	if err != nil {
		response.Fail(c, 500, "查询音色失败")
		return f, false
	}
	return f, true
}

func (SoundFontController) File(c *gin.Context) {
	f, ok := ownedFont(c, c.Query("id"))
	if !ok {
		return
	}
	resp, err := service.OpenFont(c.Request.Context(), f)
	if err != nil {
		response.Fail(c, 502, "读取音色文件失败")
		return
	}
	defer resp.Body.Close()
	headers := map[string]string{
		"Cache-Control":          "private, no-store",
		"X-Content-Type-Options": "nosniff",
	}
	c.DataFromReader(http.StatusOK, f.Size, "application/octet-stream", io.LimitReader(resp.Body, f.Size), headers)
}

func (SoundFontController) Delete(c *gin.Context) {
	var body struct {
		ID string `json:"id" binding:"required"`
	}
	if c.ShouldBindJSON(&body) != nil {
		response.Fail(c, 400, "缺少音色编号")
		return
	}
	f, ok := ownedFont(c, body.ID)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	// 先移除文件，再删除索引。Filer 的 404 也视为成功，允许数据库失败后重试。
	if service.RemoveFontFile(ctx, f.ID, f.URL) != nil {
		response.Fail(c, 502, "删除音色文件失败")
		return
	}
	if dao.DeleteFont(ctx, middleware.CurrentUserID(c), f.ID) != nil {
		response.Fail(c, 500, "删除音色记录失败，请重试")
		return
	}
	response.Success(c, nil)
}
