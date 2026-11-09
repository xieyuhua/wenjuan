package handler

import (
	"github.com/gin-gonic/gin"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/formfield"
	"formcenter/internal/pkg/pagination"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// FormHandler 表单定义 / 装修 / 开关
type FormHandler struct {
	svc *service.Services
}

// Cards 我的待办表单列表（移动端首页网格卡片）
// GET /api/forms
func (h *FormHandler) Cards(c *gin.Context) {
	cards, err := h.svc.Form.CardsForEmployee(currentUser(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"list": cards, "total": len(cards)})
}

// Detail 表单详情（含字段定义，用于渲染填写页）
// GET /api/forms/:id
func (h *FormHandler) Detail(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	card, err := h.svc.Form.DetailForEmployee(currentUser(c), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, card)
}

// FieldTypes 字段类型字典（后台字段设计器使用）
// GET /api/admin/form-field-types
func (h *FormHandler) FieldTypes(c *gin.Context) {
	types := formfield.KnownTypes()
	list := make([]gin.H, 0, len(types))
	for k, v := range types {
		list = append(list, gin.H{"value": k, "label": v})
	}
	response.OK(c, gin.H{"list": list})
}

// AdminList 后台表单列表
// GET /api/admin/forms
func (h *FormHandler) AdminList(c *gin.Context) {
	var q dto.FormQuery
	if !bindQuery(c, &q) {
		return
	}
	list, total, err := h.svc.Form.AdminList(q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pagination.NewResult(list, total, q.Query))
}

// AdminDetail 后台表单详情（编辑用，含完整字段）
// GET /api/admin/forms/:id
func (h *FormHandler) AdminDetail(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	f, err := h.svc.Form.AdminGet(id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, f)
}

// Create 新建表单
// POST /api/admin/forms
func (h *FormHandler) Create(c *gin.Context) {
	var req dto.FormUpsertReq
	if !bindJSON(c, &req) {
		return
	}
	f, err := h.svc.Form.Create(req, currentUser(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "表单创建成功", f)
}

// Update 编辑表单
// PUT /api/admin/forms/:id
func (h *FormHandler) Update(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.FormUpsertReq
	if !bindJSON(c, &req) {
		return
	}
	f, err := h.svc.Form.Update(id, req, currentUser(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "表单已保存", f)
}

// SetStatus 表单开关
// PUT /api/admin/forms/:id/status
func (h *FormHandler) SetStatus(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.FormStatusReq
	if !bindJSON(c, &req) {
		return
	}
	if err := h.svc.Form.SetStatus(id, req.Status); err != nil {
		response.Fail(c, err)
		return
	}
	msg := "表单已开启"
	if req.Status == model.StatusDisabled {
		msg = "表单已关闭"
	}
	response.OKMsg(c, msg, nil)
}

// Delete 删除表单
// DELETE /api/admin/forms/:id?force=1
func (h *FormHandler) Delete(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	force := c.Query("force") == "1" || c.Query("force") == "true"
	if err := h.svc.Form.Delete(id, force); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "表单已删除", nil)
}
