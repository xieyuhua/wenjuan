package service

import (
	"bytes"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	_ "golang.org/x/image/webp"

	"github.com/xuri/excelize/v2"
)

// 图片字段导出：把「图片上传」字段里的图片直接嵌进 Excel 单元格。
// 说明：只处理本机 /uploads 下的图片（表单上传的图片都在这里），
// 外链图片、格式不支持、文件缺失、超过总量上限时退化为写原链接文本。
const (
	exportImgMaxW    = 96  // 单张图片最大宽度（px）
	exportImgMaxH    = 96  // 单张图片最大高度（px）
	exportImgPerRow  = 2   // 同一单元格内每行并列几张
	exportImgGap     = 6   // 图片间距（px）
	exportImgPadding = 3   // 距单元格左上角内边距（px）
	exportImgColumnW = 30  // 图片列宽度（字符数，约等于 30*7 px）
	exportImgBudget  = 800 // 单次导出最多嵌入多少张图片，防止文件过大
)

// imageLinesInRow 估算一行里图片最多占几行（用于提前撑开行高，0 表示没有图片）。
// 只统计「确实能嵌入」的图片（本机文件存在且格式受支持），避免为嵌入失败的行白白撑高。
func (s *ExportService) imageLinesInRow(values map[string]interface{}, imageCols map[string]int) int {
	lines := 0
	for key := range imageCols {
		n := 0
		for _, u := range imageLinks(values[key]) {
			if p, err := s.localUploadPath(u); err == nil {
				if st, err := os.Stat(p); err == nil && !st.IsDir() {
					n++
				}
			}
		}
		if n == 0 {
			continue
		}
		if l := (n + exportImgPerRow - 1) / exportImgPerRow; l > lines {
			lines = l
		}
	}
	return lines
}

// embedCellImages 把某个单元格里的图片嵌入工作表，返回是否嵌入了图片。
// 返回 false 时，调用方应把原链接当文本写入。
func (s *ExportService) embedCellImages(
	file *excelize.File, sheet string, rowIdx, col int, raw interface{}, budget *int,
) bool {
	urls := imageLinks(raw)
	if len(urls) == 0 {
		return false
	}
	cell, _ := excelize.CoordinatesToCellName(col, rowIdx)
	embedded := 0
	failed := make([]string, 0, len(urls))
	for _, u := range urls {
		if *budget <= 0 {
			failed = append(failed, u)
			continue
		}
		data, ext, w, h, err := s.readLocalImage(u)
		if err != nil {
			failed = append(failed, u)
			continue
		}
		line := embedded / exportImgPerRow
		slot := embedded % exportImgPerRow
		scale := math.Min(exportImgMaxW/float64(w), exportImgMaxH/float64(h))
		if scale <= 0 || math.IsInf(scale, 0) {
			failed = append(failed, u)
			continue
		}
		pic := &excelize.Picture{
			Extension: ext,
			File:      data,
			Format: &excelize.GraphicOptions{
				OffsetX:         exportImgPadding + slot*(exportImgMaxW+exportImgGap),
				OffsetY:         exportImgPadding + line*(exportImgMaxH+exportImgGap),
				ScaleX:          scale,
				ScaleY:          scale,
				LockAspectRatio: true,
				AltText:         filepath.Base(u),
			},
		}
		if err := file.AddPictureFromBytes(sheet, cell, pic); err != nil {
			failed = append(failed, u)
			continue
		}
		*budget--
		embedded++
	}
	if embedded == 0 {
		return false
	}
	if len(failed) > 0 {
		// 没嵌进去的（外链 / 超上限 / 文件缺失）放到批注里，避免数据丢失
		_ = file.AddComment(sheet, excelize.Comment{
			Cell:   cell,
			Author: "导出说明",
			Text:   "以下图片未嵌入，可复制链接查看：\n" + strings.Join(failed, "\n"),
		})
	}
	return true
}

// imageLinks 从字段值里取图片链接列表（数组或单个字符串）。
func imageLinks(raw interface{}) []string {
	switch t := raw.(type) {
	case nil:
		return nil
	case string:
		if s := strings.TrimSpace(t); s != "" {
			return []string{s}
		}
		return nil
	case []string:
		out := make([]string, 0, len(t))
		for _, x := range t {
			if s := strings.TrimSpace(x); s != "" {
				out = append(out, s)
			}
		}
		return out
	case []interface{}:
		out := make([]string, 0, len(t))
		for _, x := range t {
			if s, ok := x.(string); ok {
				if s = strings.TrimSpace(s); s != "" {
					out = append(out, s)
				}
			}
		}
		return out
	default:
		return nil
	}
}

// readLocalImage 读取 /uploads 下的图片，返回字节、扩展名与像素尺寸。
// 按文件内容识别格式（不信任扩展名）：WebP 会被转成 PNG（Excel 不支持 WebP），
// SVG 等无法栅格化的格式返回错误，由调用方退化为写链接文本。
func (s *ExportService) readLocalImage(link string) ([]byte, string, int, int, error) {
	path, err := s.localUploadPath(link)
	if err != nil {
		return nil, "", 0, 0, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", 0, 0, err
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, "", 0, 0, os.ErrInvalid
	}
	switch format {
	case "png":
		return data, ".png", cfg.Width, cfg.Height, nil
	case "jpeg":
		return data, ".jpg", cfg.Width, cfg.Height, nil
	case "gif":
		return data, ".gif", cfg.Width, cfg.Height, nil
	case "webp":
		img, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			return nil, "", 0, 0, err
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return nil, "", 0, 0, err
		}
		return buf.Bytes(), ".png", cfg.Width, cfg.Height, nil
	default:
		return nil, "", 0, 0, os.ErrInvalid
	}
}

// localUploadPath 把 /uploads/2026/11/x.png 这类链接映射到本机上传目录下的文件。
// 兼容带协议域名的绝对地址、URL 编码的文件名（空格 / 中文）与大小写差异。
func (s *ExportService) localUploadPath(link string) (string, error) {
	clean := strings.TrimSpace(link)
	if i := strings.IndexAny(clean, "?#"); i >= 0 {
		clean = clean[:i]
	}
	if unescaped, err := url.PathUnescape(clean); err == nil {
		clean = unescaped
	}
	idx := strings.Index(strings.ToLower(clean), "/uploads/")
	if idx < 0 {
		return "", os.ErrInvalid
	}
	rel := strings.TrimPrefix(clean[idx+len("/uploads/"):], "/")
	if rel == "" || strings.Contains(rel, "..") {
		return "", os.ErrInvalid
	}
	root := s.cfg.App.UploadDir
	if root == "" {
		root = "./data/uploads"
	}
	return filepath.Join(root, filepath.FromSlash(rel)), nil
}

// imageRowHeight 根据图片行数算行高（磅）。
func imageRowHeight(lines int) float64 {
	if lines <= 0 {
		return 0
	}
	return float64(lines*(exportImgMaxH+exportImgGap)+exportImgPadding*2) * 0.75
}
