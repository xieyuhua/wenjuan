package handler

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"formcenter/internal/dto"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// 外部预约（免登录）：门店 / 时段 / 下单 / 凭手机号查我的预约 / 取消。
// 这些接口不校验登录态，靠手机号归属来约束「只能看、只能取消自己的预约」。

// GuestConfig 外部预约初始化数据（开关 + 可选门店 + 可预约日期）
// GET /api/public/booking/config
func (h *BookingHandler) GuestConfig(c *gin.Context) {
	enabled := h.svc.Booking.GuestEnabled()
	stores, err := h.svc.Booking.GuestStores()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{
		"enabled": enabled,
		"stores":  stores,
		"dates":   service.GuestDates(),
	})
}

// GuestShifts 外部预预约：某门店某天的可预约时段
// GET /api/public/booking/shifts?storeId=1&date=2026-11-10
func (h *BookingHandler) GuestShifts(c *gin.Context) {
	if !h.svc.Booking.GuestEnabled() {
		response.Fail(c, apperr.BadRequest("当前未开放外部预约，请联系门店工作人员"))
		return
	}
	storeID, _ := strconv.ParseUint(c.Query("storeId"), 10, 64)
	list, err := h.svc.Booking.ShiftsOnDate(storeID, c.Query("date"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"list": list})
}

// GuestCreate 外部预约下单（姓名 + 手机号）
// POST /api/public/booking/orders
func (h *BookingHandler) GuestCreate(c *gin.Context) {
	var req dto.GuestBookingReq
	if err := c.ShouldBindJSON(&req); err != nil || req.ShiftID == 0 {
		response.Fail(c, apperr.BadRequest("请选择要预约的时段"))
		return
	}
	order, err := h.svc.Booking.GuestBook(req, c.ClientIP())
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "预约成功，请按时到店", gin.H{"order": order})
}

// GuestMine 外部预约：凭手机号查看自己的预约
// POST /api/public/booking/orders/mine  {"mobile":"13800000000"}
func (h *BookingHandler) GuestMine(c *gin.Context) {
	var req dto.GuestQueryReq
	_ = c.ShouldBindJSON(&req)
	if strings.TrimSpace(req.Mobile) == "" {
		response.Fail(c, apperr.BadRequest("请先填写预约时使用的手机号"))
		return
	}
	list, err := h.svc.Booking.GuestOrders(req.Mobile)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"list": list})
}

// GuestCancel 外部预约：凭手机号取消自己的预约
// POST /api/public/booking/orders/:id/cancel  {"mobile":"...","reason":"..."}
func (h *BookingHandler) GuestCancel(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.GuestCancelReq
	_ = c.ShouldBindJSON(&req)
	order, err := h.svc.Booking.GuestCancel(req.Mobile, id, req.Reason)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "预约已取消", gin.H{"order": order})
}
