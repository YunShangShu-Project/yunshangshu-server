package handler

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"yunshanghua/internal/config"
)

var allowedImageMIME = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

type UploadHandler struct {
	cfg config.UploadConfig
}

func NewUploadHandler(cfg config.UploadConfig) *UploadHandler {
	return &UploadHandler{cfg: cfg}
}

func (h *UploadHandler) UploadImage(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		BadRequest(c, "请上传名为 file 的图片文件")
		return
	}

	if fileHeader.Size <= 0 || fileHeader.Size > h.cfg.MaxSizeBytes {
		BadRequest(c, fmt.Sprintf("图片大小需在 1B 至 %dMB 之间", h.cfg.MaxSizeBytes/(1024*1024)))
		return
	}

	src, err := fileHeader.Open()
	if err != nil {
		HandleError(c, err)
		return
	}
	defer src.Close()

	// 读取文件头魔数检测真实 MIME 类型，防止伪造扩展名
	head := make([]byte, 512)
	n, err := src.Read(head)
	if err != nil && err != io.EOF {
		HandleError(c, err)
		return
	}
	mimeType := http.DetectContentType(head[:n])
	ext, ok := allowedImageMIME[mimeType]
	if !ok {
		BadRequest(c, "仅支持 JPG、PNG、WebP 格式图片")
		return
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		HandleError(c, err)
		return
	}

	subDir := time.Now().Format("200601")
	targetDir := filepath.Join(h.cfg.Dir, subDir)
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		HandleError(c, err)
		return
	}

	filename := randomHex(12) + ext
	fullPath := filepath.Join(targetDir, filename)

	dst, err := os.Create(fullPath)
	if err != nil {
		HandleError(c, err)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, src); err != nil {
		HandleError(c, err)
		return
	}

	prefix := strings.TrimRight(h.cfg.PublicPrefix, "/")
	urlPath := fmt.Sprintf("%s/%s/%s", prefix, subDir, filename)

	Created(c, gin.H{
		"url":      urlPath,
		"filename": filename,
		"size":     fileHeader.Size,
		"mime":     mimeType,
	})
}

func randomHex(numBytes int) string {
	b := make([]byte, numBytes)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
