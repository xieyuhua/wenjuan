package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"formcenter/internal/config"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/repository"
)

// UploadService 图片/图标上传（本地磁盘存储 + URL 返回）
type UploadService struct {
	repos *repository.Repos
	cfg   *config.Config
}

func NewUploadService(repos *repository.Repos, cfg *config.Config) *UploadService {
	return &UploadService{repos: repos, cfg: cfg}
}

const maxUploadSize = 10 << 20 // 10MB

var allowedExt = map[string]string{
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".gif": "image/gif", ".webp": "image/webp", ".svg": "image/svg+xml",
}

// Save 保存上传文件，返回可访问 URL。
func (s *UploadService) Save(emp *model.Employee, file *multipart.FileHeader) (*model.Attachment, error) {
	if file == nil {
		return nil, apperr.BadRequest("请选择文件")
	}
	if file.Size > maxUploadSize {
		return nil, apperr.BadRequest("文件不能超过 10MB")
	}
	ext := strings.ToLower(filepath.Ext(file.Filename))
	mime, ok := allowedExt[ext]
	if !ok {
		return nil, apperr.BadRequest("仅支持 png/jpg/gif/webp/svg 图片")
	}
	now := time.Now()
	subDir := now.Format("200601")
	dir := filepath.Join(s.cfg.App.UploadDir, subDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, apperr.Internal("创建上传目录失败")
	}
	stored := fmt.Sprintf("%s%s", randomHex(16), ext)
	dst := filepath.Join(dir, stored)

	src, err := file.Open()
	if err != nil {
		return nil, apperr.Internal("读取上传文件失败")
	}
	defer src.Close()

	out, err := os.Create(dst)
	if err != nil {
		return nil, apperr.Internal("保存文件失败")
	}
	defer out.Close()
	if _, err := out.ReadFrom(src); err != nil {
		return nil, apperr.Internal("写入文件失败")
	}

	url := fmt.Sprintf("/uploads/%s/%s", subDir, stored)
	att := &model.Attachment{
		EmployeeID: emp.ID, Filename: file.Filename, StoredName: stored,
		URL: url, Size: file.Size, Mime: mime,
	}
	if err := s.repos.Attachment.Create(att); err != nil {
		return nil, err
	}
	return att, nil
}

func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b)
}
