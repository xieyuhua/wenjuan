package handler

import (
	"github.com/gin-gonic/gin"

	"formcenter/internal/dto"
	"formcenter/internal/pkg/pagination"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// OrgHandler 组织架构（部门 / 员工 / 企微同步）
type OrgHandler struct {
	svc *service.Services
}

// Tree 部门树
// GET /api/admin/org/tree
func (h *OrgHandler) Tree(c *gin.Context) {
	tree, err := h.svc.Org.Tree(false)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"list": tree})
}

// DeptOptions 部门下拉选项
// GET /api/admin/org/depts/options
func (h *OrgHandler) DeptOptions(c *gin.Context) {
	list, err := h.svc.Org.DeptOptions()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"list": list})
}

// CreateDept 新增部门
// POST /api/admin/org/depts
func (h *OrgHandler) CreateDept(c *gin.Context) {
	var req dto.DeptUpsertReq
	if !bindJSON(c, &req) {
		return
	}
	d, err := h.svc.Org.CreateDept(req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "部门创建成功", d)
}

// UpdateDept 编辑部门
// PUT /api/admin/org/depts/:id
func (h *OrgHandler) UpdateDept(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.DeptUpsertReq
	if !bindJSON(c, &req) {
		return
	}
	d, err := h.svc.Org.UpdateDept(id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "部门已保存", d)
}

// DeleteDept 删除部门
// DELETE /api/admin/org/depts/:id
func (h *OrgHandler) DeleteDept(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.Org.DeleteDept(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "部门已删除", nil)
}

// Employees 员工列表
// GET /api/admin/org/employees
func (h *OrgHandler) Employees(c *gin.Context) {
	var q dto.EmployeeQuery
	if !bindQuery(c, &q) {
		return
	}
	list, total, err := h.svc.Org.EmployeeList(q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pagination.NewResult(list, total, q.Query))
}

// CreateEmployee 新增员工
// POST /api/admin/org/employees
func (h *OrgHandler) CreateEmployee(c *gin.Context) {
	var req dto.EmployeeUpsertReq
	if !bindJSON(c, &req) {
		return
	}
	e, err := h.svc.Org.CreateEmployee(currentUser(c), req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "员工创建成功", e)
}

// UpdateEmployee 编辑员工
// PUT /api/admin/org/employees/:id
func (h *OrgHandler) UpdateEmployee(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.EmployeeUpsertReq
	if !bindJSON(c, &req) {
		return
	}
	e, err := h.svc.Org.UpdateEmployee(currentUser(c), id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "员工已保存", e)
}

// DeleteEmployee 停用员工
// DELETE /api/admin/org/employees/:id
func (h *OrgHandler) DeleteEmployee(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.Org.DeleteEmployee(currentUser(c), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "员工已停用", nil)
}

// ResetPassword 重置密码
// POST /api/admin/org/employees/:id/reset-password
func (h *OrgHandler) ResetPassword(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req struct {
		Password string `json:"password"`
	}
	_ = c.ShouldBindJSON(&req)
	if err := h.svc.Org.ResetPassword(currentUser(c), id, req.Password); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "密码已重置", gin.H{"password": defaultPassword(req.Password)})
}

// Sync 企业微信通讯录同步（异步启动，立即返回任务快照；进度用 SyncProgress 查询）
// POST /api/admin/org/sync   body { "disableMissing": false }
func (h *OrgHandler) Sync(c *gin.Context) {
	var req struct {
		DisableMissing bool `json:"disableMissing"`
	}
	_ = c.ShouldBindJSON(&req)
	progress, err := h.svc.Org.StartSyncFromWeCom(req.DisableMissing)
	if err != nil {
		response.Fail(c, err)
		return
	}
	msg := "同步任务已启动"
	if progress.Status == service.SyncStatusRunning && progress.StartedAt != "" {
		msg = "同步任务已在执行中"
	}
	response.OKMsg(c, msg, progress)
}

// SyncProgress 查询通讯录同步进度
// GET /api/admin/org/sync/progress
func (h *OrgHandler) SyncProgress(c *gin.Context) {
	response.OK(c, h.svc.Org.SyncProgressSnapshot())
}

func defaultPassword(p string) string {
	if p == "" {
		return "123456"
	}
	return p
}
