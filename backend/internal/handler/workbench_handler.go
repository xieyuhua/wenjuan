package handler

import (
	"github.com/gin-gonic/gin"

	"formcenter/internal/dto"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// WorkbenchHandler 工作台（首页）
type WorkbenchHandler struct {
	svc *service.Services
}

// Boards 员工端工作台（启用分类 + 对该员工可见的入口）
// GET /api/workbench
func (h *WorkbenchHandler) Boards(c *gin.Context) {
	emp := currentUser(c)
	if emp == nil {
		response.Fail(c, apperr.Unauthorized("登录状态已失效"))
		return
	}
	groups, err := h.svc.Workbench.Boards(emp)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"groups": groups})
}

// Open 打开入口：返回已追加授权参数的地址
// POST /api/workbench/apps/:id/open
func (h *WorkbenchHandler) Open(c *gin.Context) {
	emp := currentUser(c)
	if emp == nil {
		response.Fail(c, apperr.Unauthorized("登录状态已失效"))
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	resp, err := h.svc.Workbench.Open(emp, id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, resp)
}

// AdminList 后台：分类 + 入口（含停用）
// GET /api/admin/workbench
func (h *WorkbenchHandler) AdminList(c *gin.Context) {
	data, err := h.svc.Workbench.AdminList(c.Query("keyword"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, data)
}

// CreateCategory 新增分类
// POST /api/admin/workbench/categories
func (h *WorkbenchHandler) CreateCategory(c *gin.Context) {
	var req dto.WorkbenchCategoryReq
	if !bindJSON(c, &req) {
		return
	}
	item, err := h.svc.Workbench.CreateCategory(req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "分类已创建", item)
}

// UpdateCategory 编辑分类
// PUT /api/admin/workbench/categories/:id
func (h *WorkbenchHandler) UpdateCategory(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.WorkbenchCategoryReq
	if !bindJSON(c, &req) {
		return
	}
	item, err := h.svc.Workbench.UpdateCategory(id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "分类已保存", item)
}

// DeleteCategory 删除分类
// DELETE /api/admin/workbench/categories/:id
func (h *WorkbenchHandler) DeleteCategory(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.Workbench.DeleteCategory(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "分类已删除", nil)
}

// SortCategories 分类拖动排序
// PUT /api/admin/workbench/sort/categories
func (h *WorkbenchHandler) SortCategories(c *gin.Context) {
	var items []dto.WorkbenchSortItem
	if !bindJSON(c, &items) {
		return
	}
	if err := h.svc.Workbench.SortCategories(items); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "排序已保存", nil)
}

// CreateApp 新增入口
// POST /api/admin/workbench/apps
func (h *WorkbenchHandler) CreateApp(c *gin.Context) {
	var req dto.WorkbenchAppReq
	if !bindJSON(c, &req) {
		return
	}
	item, err := h.svc.Workbench.CreateApp(req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "入口已创建", item)
}

// UpdateApp 编辑入口
// PUT /api/admin/workbench/apps/:id
func (h *WorkbenchHandler) UpdateApp(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.WorkbenchAppReq
	if !bindJSON(c, &req) {
		return
	}
	item, err := h.svc.Workbench.UpdateApp(id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "入口已保存", item)
}

// DeleteApp 删除入口
// DELETE /api/admin/workbench/apps/:id
func (h *WorkbenchHandler) DeleteApp(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.Workbench.DeleteApp(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "入口已删除", nil)
}

// SortApps 入口拖动排序（可跨分类）
// PUT /api/admin/workbench/sort/apps
func (h *WorkbenchHandler) SortApps(c *gin.Context) {
	var items []dto.WorkbenchSortItem
	if !bindJSON(c, &items) {
		return
	}
	if err := h.svc.Workbench.SortApps(items); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "排序已保存", nil)
}
