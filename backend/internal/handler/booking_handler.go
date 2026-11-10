package handler

import (
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"formcenter/internal/dto"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/pagination"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// BookingHandler 门店预约与排班（插件 booking）
type BookingHandler struct {
	svc *service.Services
}

// Stores 员工端可选门店
// GET /api/booking/stores
func (h *BookingHandler) Stores(c *gin.Context) {
	list, err := h.svc.Booking.Stores()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"list": list})
}

// Shifts 员工端某门店某天的可预约时段
// GET /api/booking/shifts?storeId=1&date=2026-11-10
func (h *BookingHandler) Shifts(c *gin.Context) {
	storeID, _ := strconv.ParseUint(c.Query("storeId"), 10, 64)
	list, err := h.svc.Booking.ShiftsOnDate(storeID, c.Query("date"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"list": list})
}

// MyOrders 我的预约
// GET /api/booking/orders/mine
func (h *BookingHandler) MyOrders(c *gin.Context) {
	emp := currentUser(c)
	if emp == nil {
		response.Fail(c, apperr.Unauthorized("登录状态已失效"))
		return
	}
	var q dto.BookingOrderQuery
	if !bindQuery(c, &q) {
		return
	}
	list, total, err := h.svc.Booking.MyOrders(emp, q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pagination.NewResult(h.svc.Booking.DecorateOrders(emp, list), total, q.Query))
}

// ScopeOrders 预约记录（按「可查看范围」收敛：本人 / 同门店）
// GET /api/booking/orders/scope
func (h *BookingHandler) ScopeOrders(c *gin.Context) {
	emp := currentUser(c)
	if emp == nil {
		response.Fail(c, apperr.Unauthorized("登录状态已失效"))
		return
	}
	var q dto.BookingOrderQuery
	if !bindQuery(c, &q) {
		return
	}
	list, total, err := h.svc.Booking.ScopeOrders(emp, q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pagination.NewResult(h.svc.Booking.DecorateOrders(emp, list), total, q.Query))
}

// Config 移动端预约权限配置（查看范围 / 能否确认到店）
// GET /api/booking/config
func (h *BookingHandler) Config(c *gin.Context) {
	emp := currentUser(c)
	if emp == nil {
		response.Fail(c, apperr.Unauthorized("登录状态已失效"))
		return
	}
	response.OK(c, gin.H{
		"viewMode":       h.svc.Setting.BookingViewMode(),
		"checkinEnabled": h.svc.Setting.BookingCheckinEnabled(),
		"confirmMode":    h.svc.Setting.BookingConfirmMode(),
		"canCheckin":     h.svc.Setting.BookingCheckinEnabled() && (emp.IsAdminLike() || h.svc.Setting.BookingConfirmMode() != service.BookingConfirmAdmin),
	})
}

// Checkin 移动端确认到店
// POST /api/booking/orders/:id/checkin
func (h *BookingHandler) Checkin(c *gin.Context) {
	emp := currentUser(c)
	if emp == nil {
		response.Fail(c, apperr.Unauthorized("登录状态已失效"))
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	o, err := h.svc.Booking.Checkin(emp, id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "已确认到店", o)
}

// Create 提交预约
// POST /api/booking/orders
func (h *BookingHandler) Create(c *gin.Context) {
	emp := currentUser(c)
	if emp == nil {
		response.Fail(c, apperr.Unauthorized("登录状态已失效"))
		return
	}
	var req dto.BookingCreateReq
	if !bindJSON(c, &req) {
		return
	}
	order, err := h.svc.Booking.Book(emp, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "预约成功", order)
}

// CancelMine 取消自己的预约
// POST /api/booking/orders/:id/cancel
func (h *BookingHandler) CancelMine(c *gin.Context) {
	emp := currentUser(c)
	if emp == nil {
		response.Fail(c, apperr.Unauthorized("登录状态已失效"))
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.BookingCancelReq
	_ = c.ShouldBindJSON(&req)
	order, err := h.svc.Booking.CancelMine(emp, id, req.Reason)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "预约已取消", order)
}

// ---------- 后台 ----------

// AdminShifts 排班列表
// GET /api/admin/booking/shifts
func (h *BookingHandler) AdminShifts(c *gin.Context) {
	var q dto.BookingShiftQuery
	if !bindQuery(c, &q) {
		return
	}
	list, total, err := h.svc.Booking.AdminShifts(q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pagination.NewResult(list, total, q.Query))
}

// CreateShift 新增排班
// POST /api/admin/booking/shifts
func (h *BookingHandler) CreateShift(c *gin.Context) {
	var req dto.BookingShiftReq
	if !bindJSON(c, &req) {
		return
	}
	sh, err := h.svc.Booking.CreateShift(req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "排班已新增", sh)
}

// UpdateShift 编辑排班
// PUT /api/admin/booking/shifts/:id
func (h *BookingHandler) UpdateShift(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.BookingShiftReq
	if !bindJSON(c, &req) {
		return
	}
	sh, err := h.svc.Booking.UpdateShift(id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "排班已保存", sh)
}

// DeleteShift 删除排班
// DELETE /api/admin/booking/shifts/:id
func (h *BookingHandler) DeleteShift(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	if err := h.svc.Booking.DeleteShift(id); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "排班已删除", nil)
}

// BulkCreate 批量生成排班
// POST /api/admin/booking/shifts/bulk
func (h *BookingHandler) BulkCreate(c *gin.Context) {
	var req dto.BookingBulkReq
	if !bindJSON(c, &req) {
		return
	}
	n, err := h.svc.Booking.BulkCreate(req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "已生成排班", gin.H{"created": n})
}

// AdminOrders 预约记录
// GET /api/admin/booking/orders
func (h *BookingHandler) AdminOrders(c *gin.Context) {
	var q dto.BookingOrderQuery
	if !bindQuery(c, &q) {
		return
	}
	list, total, err := h.svc.Booking.AdminOrders(q)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, pagination.NewResult(list, total, q.Query))
}

// Confirm 确认预约
// POST /api/admin/booking/orders/:id/confirm
func (h *BookingHandler) Confirm(c *gin.Context) {
	emp := currentUser(c)
	if emp == nil {
		response.Fail(c, apperr.Unauthorized("登录状态已失效"))
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	o, err := h.svc.Booking.ConfirmOrder(emp, id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "预约已确认", o)
}

// Done 标记到店完成
// POST /api/admin/booking/orders/:id/done
func (h *BookingHandler) Done(c *gin.Context) {
	emp := currentUser(c)
	if emp == nil {
		response.Fail(c, apperr.Unauthorized("登录状态已失效"))
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	o, err := h.svc.Booking.DoneOrder(emp, id)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "已标记为完成", o)
}

// Cancel 后台取消预约
// POST /api/admin/booking/orders/:id/cancel
func (h *BookingHandler) Cancel(c *gin.Context) {
	emp := currentUser(c)
	if emp == nil {
		response.Fail(c, apperr.Unauthorized("登录状态已失效"))
		return
	}
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.BookingCancelReq
	_ = c.ShouldBindJSON(&req)
	o, err := h.svc.Booking.CancelOrder(emp, id, req.Reason)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "预约已取消", o)
}

// Stats 预约统计
// GET /api/admin/booking/stats
func (h *BookingHandler) Stats(c *gin.Context) {
	st, err := h.svc.Booking.Stats()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, st)
}

// ShiftTemplate 下载排班导入模板
// GET /api/admin/booking/shifts/template
func (h *BookingHandler) ShiftTemplate(c *gin.Context) {
	data, err := h.svc.Booking.ShiftTemplate()
	if err != nil {
		response.Fail(c, apperr.Internal("生成模板失败：%v", err))
		return
	}
	name := fmt.Sprintf("排班导入模板_%s.xlsx", time.Now().Format("20060102"))
	c.Header("Content-Disposition", "attachment; filename=booking-shifts-template.xlsx; filename*=UTF-8''"+url.PathEscape(name))
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}

// ImportShifts 表格导入排班
// POST /api/admin/booking/shifts/import
func (h *BookingHandler) ImportShifts(c *gin.Context) {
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

	res, err := h.svc.Booking.ImportShifts(rd)
	if err != nil {
		response.Fail(c, err)
		return
	}
	msg := fmt.Sprintf("导入完成：新增 %d 条，未变化 %d 条，失败 %d 条", res.Created, res.Unchanged, res.Failed)
	response.OKMsg(c, msg, res)
}

// ExportShifts 导出排班表格（按当前筛选条件）
// GET /api/admin/booking/shifts/export
func (h *BookingHandler) ExportShifts(c *gin.Context) {
	var q dto.BookingShiftQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.Fail(c, apperr.BadRequest("查询条件有误：%v", err))
		return
	}
	data, err := h.svc.Booking.ExportShifts(q)
	if err != nil {
		response.Fail(c, apperr.Internal("导出失败：%v", err))
		return
	}
	name := fmt.Sprintf("门店排班_%s.xlsx", time.Now().Format("200601021504"))
	c.Header("Content-Disposition", "attachment; filename=booking-shifts.xlsx; filename*=UTF-8''"+url.PathEscape(name))
	c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", data)
}
