package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"formcenter/internal/dto"
	"formcenter/internal/pkg/pagination"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// StoreHandler 门店
type StoreHandler struct {
	svc *service.Services
}

// Search 门店下拉搜索（远程搜索，供表单选择）
// GET /api/stores/search?keyword=上海&limit=20
func (h *StoreHandler) Search(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	list, err := h.svc.Store.Search(c.Query("keyword"), limit)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"list": list})
}

// List 后台门店列表
// GET /api/admin/stores
func (h *StoreHandler) List(c *gin.Context) {
	var q dto.StoreQuery
	if !bindQuery(c, &q) {
		return
	}
	list, total, err := h.svc.Store.List(q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pagination.NewResult(list, total, q.Query))
}

// Regions 区域列表
// GET /api/admin/stores/regions
func (h *StoreHandler) Regions(c *gin.Context) {
	list, err := h.svc.Store.Regions()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"list": list})
}

// Detail 门店详情
// GET /api/admin/stores/:id
func (h *StoreHandler) Detail(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	st, err := h.svc.Store.Detail(id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, st)
}

// Members 门店人员（按门店编码关联，岗位固定编码标识店长/区域经理）
// GET /api/admin/stores/:id/members
func (h *StoreHandler) Members(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	st, err := h.svc.Store.Detail(id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	list, total, err := h.svc.Store.Members(id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"store": st, "list": list, "total": total})
}

// Create 新增门店
// POST /api/admin/stores
func (h *StoreHandler) Create(c *gin.Context) {
	var req dto.StoreUpsertReq
	if !bindJSON(c, &req) {
		return
	}
	st, err := h.svc.Store.Create(req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "门店创建成功", st)
}

// Update 编辑门店
// PUT /api/admin/stores/:id
func (h *StoreHandler) Update(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.StoreUpsertReq
	if !bindJSON(c, &req) {
		return
	}
	st, err := h.svc.Store.Update(id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "门店已保存", st)
}

// Delete 删除门店
// DELETE /api/admin/stores/:id
func (h *StoreHandler) Delete(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.Store.Delete(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "门店已删除", nil)
}
