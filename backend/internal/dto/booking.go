package dto

import "formcenter/internal/pkg/pagination"

// ---------- 门店预约与排班（插件 booking） ----------

// BookingShiftQuery 排班列表查询
type BookingShiftQuery struct {
	StoreID  uint64 `form:"storeId"`
	Date     string `form:"date"`
	DateFrom string `form:"dateFrom"`
	DateTo   string `form:"dateTo"`
	Status   *int8  `form:"status"`
	pagination.Query
}

// BookingShiftReq 新增 / 编辑排班
type BookingShiftReq struct {
	StoreID   uint64 `json:"storeId"`
	ShiftDate string `json:"shiftDate"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	Capacity  int    `json:"capacity"`
	Status    *int8  `json:"status"`
	Remark    string `json:"remark"`
}

// BookingSlot 批量生成用的时段
type BookingSlot struct {
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	Capacity  int    `json:"capacity"`
}

// BookingBulkReq 批量生成排班
type BookingBulkReq struct {
	StoreIDs []uint64      `json:"storeIds"`
	DateFrom string        `json:"dateFrom"`
	DateTo   string        `json:"dateTo"`
	Weekdays []int         `json:"weekdays"`
	Slots    []BookingSlot `json:"slots"`
	Remark   string        `json:"remark"`
}

// BookingOrderQuery 预约记录查询
type BookingOrderQuery struct {
	StoreID  uint64 `form:"storeId"`
	ShiftID  uint64 `form:"shiftId"`
	Status   string `form:"status"`
	DateFrom string `form:"dateFrom"`
	DateTo   string `form:"dateTo"`
	Keyword  string `form:"keyword"`
	pagination.Query
}

// BookingCreateReq 员工端提交预约
type BookingCreateReq struct {
	ShiftID uint64 `json:"shiftId" binding:"required"`
	Remark  string `json:"remark"`
}

// BookingCancelReq 取消预约
type BookingCancelReq struct {
	Reason string `json:"reason"`
}

// ShiftImportRow 排班导入的问题行
type ShiftImportRow struct {
	Row       int    `json:"row"`
	StoreCode string `json:"storeCode"`
	Date      string `json:"date"`
	Slot      string `json:"slot"`
	Message   string `json:"message"`
}

// ShiftImportResult 排班导入结果
type ShiftImportResult struct {
	Total      int              `json:"total"`
	Created    int              `json:"created"`
	Unchanged  int              `json:"unchanged"`
	Failed     int              `json:"failed"`
	DurationMs int64            `json:"durationMs"`
	Errors     []ShiftImportRow `json:"errors"`
}

// BookingStoreView 员工端可选门店
type BookingStoreView struct {
	ID   uint64 `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	City string `json:"city"`
}
