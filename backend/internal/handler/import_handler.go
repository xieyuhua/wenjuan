package handler

import (
	"fmt"
	"net/url"
	"time"

	"github.com/gin-gonic/gin"

	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// ImportHandler 组织架构 / 门店 / 门店人员 的统一导入、模板下载与导出核查
type ImportHandler struct {
	svc *service.Services
}

// Template GET /admin/import/template 下载导入模板
func (h *ImportHandler) Template(c *gin.Context) {
	data, err := h.svc.Import.Template()
	if err != nil {
		response.Fail(c, apperr.Internal("生成模板失败：%v", err))
		return
	}
	name := fmt.Sprintf("组织架构门店导入模板_%s.xlsx", time.Now().Format("20060102"))
	c.Header("Content-Disposition", "attachment; filename=import-template.xlsx; filename*=UTF-8''"+url.PathEscape(name))
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// Upload POST /admin/import/org 上传并导入（统一表格：组织架构 / 门店 / 门店人员）
func (h *ImportHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, apperr.BadRequest("请选择要导入的 Excel 文件（字段名 file）"))
		return
	}
	if file.Size > 10<<20 {
		response.Fail(c, apperr.BadRequest("文件过大，请控制在 10MB 以内"))
		return
	}
	rd, err := file.Open()
	if err != nil {
		response.Fail(c, apperr.BadRequest("读取文件失败：%v", err))
		return
	}
	defer rd.Close()

	res, err := h.svc.Import.Import(rd)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, res)
}

// Export GET /admin/import/export 导出当前数据（与模板同结构，可直接回导）+ 关联核查
func (h *ImportHandler) Export(c *gin.Context) {
	data, err := h.svc.Import.Export()
	if err != nil {
		response.Fail(c, apperr.Internal("导出失败：%v", err))
		return
	}
	name := fmt.Sprintf("组织架构门店数据_%s.xlsx", time.Now().Format("200601021504"))
	c.Header("Content-Disposition", "attachment; filename=org-export.xlsx; filename*=UTF-8''"+url.PathEscape(name))
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// Check GET /admin/import/check 关联核查（门店 ↔ 组织架构、人员 ↔ 门店）
func (h *ImportHandler) Check(c *gin.Context) {
	issues, err := h.svc.Import.CheckRelations()
	if err != nil {
		response.Fail(c, apperr.Internal("核查失败：%v", err))
		return
	}
	response.OK(c, gin.H{"total": len(issues), "issues": issues})
}
