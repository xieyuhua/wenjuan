package handler

import (
	"fmt"
	"net/url"

	"github.com/gin-gonic/gin"

	"formcenter/internal/dto"
	"formcenter/internal/pkg/pagination"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// SubmissionHandler 提交记录 / 核销 / 导出
type SubmissionHandler struct {
	svc *service.Services
}

// Create 提交表单
// POST /api/submissions
func (h *SubmissionHandler) Create(c *gin.Context) {
	var req dto.SubmissionCreateReq
	if !bindJSON(c, &req) {
		return
	}
	sub, err := h.svc.Submission.Create(currentUser(c), req, c.ClientIP())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "提交成功", sub)
}

// Mine 我的提交记录
// GET /api/submissions/mine
func (h *SubmissionHandler) Mine(c *gin.Context) {
	var q dto.SubmissionQuery
	if !bindQuery(c, &q) {
		return
	}
	q.Mine = true
	list, total, err := h.svc.Submission.List(currentUser(c), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pagination.NewResult(list, total, q.Query))
}

// MineSummary 我的提交概况
// GET /api/submissions/mine/summary
func (h *SubmissionHandler) MineSummary(c *gin.Context) {
	sum, err := h.svc.Submission.MineSummary(currentUser(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, sum)
}

// Detail 记录详情（本人或管理员）
// GET /api/submissions/:id
func (h *SubmissionHandler) Detail(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	sub, err := h.svc.Submission.Detail(currentUser(c), id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, sub)
}

// Cancel 作废本人记录
// POST /api/submissions/:id/cancel
func (h *SubmissionHandler) Cancel(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.CancelReq
	_ = c.ShouldBindJSON(&req)
	if err := h.svc.Submission.Cancel(currentUser(c), id, req.Reason); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "记录已作废", nil)
}

// AdminList 全部提交记录（后台）
// GET /api/admin/submissions
func (h *SubmissionHandler) AdminList(c *gin.Context) {
	var q dto.SubmissionQuery
	if !bindQuery(c, &q) {
		return
	}
	q.Mine = false
	list, total, err := h.svc.Submission.List(currentUser(c), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pagination.NewResult(list, total, q.Query))
}

// VerifySelf 员工端核销（本人/同部门同事，权限由核销模式决定）
// POST /api/submissions/:id/verify
func (h *SubmissionHandler) VerifySelf(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.VerifyReq
	_ = c.ShouldBindJSON(&req)
	sub, err := h.svc.Submission.Verify(currentUser(c), id, req.Remark)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "核销成功", sub)
}

// VerifyDesk 核销台：按表单筛选 + 关键字（核销码/姓名/手机号/门店）查询待核销记录
// GET /api/verify/records
func (h *SubmissionHandler) VerifyDesk(c *gin.Context) {
	var q dto.VerifyDeskQuery
	if !bindQuery(c, &q) {
		return
	}
	list, total, err := h.svc.Submission.VerifyDesk(currentUser(c), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pagination.NewResult(list, total, q.Query))
}

// VerifyForms 核销台可选表单
// GET /api/verify/forms
func (h *SubmissionHandler) VerifyForms(c *gin.Context) {
	list, err := h.svc.Submission.VerifyForms(currentUser(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, list)
}

// Verify 核销通过
// POST /api/admin/submissions/:id/verify
func (h *SubmissionHandler) Verify(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.VerifyReq
	_ = c.ShouldBindJSON(&req)
	sub, err := h.svc.Submission.Verify(currentUser(c), id, req.Remark)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "核销成功", sub)
}

// Reject 核销驳回
// POST /api/admin/submissions/:id/reject
func (h *SubmissionHandler) Reject(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.VerifyReq
	_ = c.ShouldBindJSON(&req)
	sub, err := h.svc.Submission.Reject(currentUser(c), id, req.Remark)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "已驳回", sub)
}

// CancelAdmin 管理员作废
// POST /api/admin/submissions/:id/cancel
func (h *SubmissionHandler) CancelAdmin(c *gin.Context) {
	h.Cancel(c)
}

// Delete 删除记录
// DELETE /api/admin/submissions/:id
func (h *SubmissionHandler) Delete(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.Submission.Delete(currentUser(c), id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "记录已删除", nil)
}

// Export 导出 Excel（带组织层级）
// GET /api/admin/submissions/export
func (h *SubmissionHandler) Export(c *gin.Context) {
	var q dto.SubmissionQuery
	if !bindQuery(c, &q) {
		return
	}
	if q.Mine {
		q.Mine = true
	}
	res, err := h.svc.Export.Export(currentUser(c), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="export.xlsx"; filename*=UTF-8''%s`, url.PathEscape(res.Filename)))
	c.Header("X-Export-Rows", fmt.Sprint(res.Rows))
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", res.Data)
}

// ExportableForms 员工端可查看 / 导出记录的表单（表单配置了导出权限才会出现）
// GET /api/my/exportable-forms
func (h *SubmissionHandler) ExportableForms(c *gin.Context) {
	list, err := h.svc.Export.ExportableForms(currentUser(c))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"list": list})
}

// FormRecords 查看某个表单的全部提交记录（需该表单的导出权限）
// GET /api/my/form-records?formId=1
func (h *SubmissionHandler) FormRecords(c *gin.Context) {
	var q dto.FormRecordsQuery
	if !bindQuery(c, &q) {
		return
	}
	list, total, err := h.svc.Export.FormRecords(currentUser(c), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pagination.NewResult(list, total, q.Query))
}

// ExportFormRecords 导出表单记录（formId 为空 = 全部可导出表单，每个表单一个 Sheet）
// GET /api/my/form-export?formId=1
func (h *SubmissionHandler) ExportFormRecords(c *gin.Context) {
	var q dto.FormRecordsExportQuery
	if !bindQuery(c, &q) {
		return
	}
	res, err := h.svc.Export.ExportFormRecords(currentUser(c), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="form-records.xlsx"; filename*=UTF-8''%s`, url.PathEscape(res.Filename)))
	c.Header("X-Export-Rows", fmt.Sprint(res.Rows))
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", res.Data)
}

// MineExport 导出我自己的记录
// GET /api/submissions/mine/export
func (h *SubmissionHandler) MineExport(c *gin.Context) {
	var q dto.SubmissionQuery
	if !bindQuery(c, &q) {
		return
	}
	q.Mine = true
	res, err := h.svc.Export.Export(currentUser(c), q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="my-records.xlsx"; filename*=UTF-8''%s`, url.PathEscape(res.Filename)))
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", res.Data)
}

// Stats 后台统计
// GET /api/admin/stats
func (h *SubmissionHandler) Stats(c *gin.Context) {
	stats, err := h.svc.Submission.Stats()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, stats)
}
