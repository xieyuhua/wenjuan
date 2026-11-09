package handler

import (
	"github.com/gin-gonic/gin"

	"formcenter/internal/dto"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/pagination"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// UploadHandler 图片上传（表单图标、表单图片字段）
type UploadHandler struct {
	svc *service.Services
}

// Upload
// POST /api/upload  (multipart/form-data, field: file)
func (h *UploadHandler) Upload(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, apperr.BadRequest("请选择要上传的图片"))
		return
	}
	att, err := h.svc.Upload.Save(currentUser(c), file)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, att)
}

// LogHandler 操作日志
type LogHandler struct {
	svc *service.Services
}

// List 操作日志列表
// GET /api/admin/logs
func (h *LogHandler) List(c *gin.Context) {
	var q dto.LogQuery
	if !bindQuery(c, &q) {
		return
	}
	list, total, err := h.svc.Log.List(q.Keyword, q.Module, q.Query.Page, q.Query.PageSize)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pagination.NewResult(list, total, q.Query))
}
