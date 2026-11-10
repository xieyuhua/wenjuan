package dto

import "formcenter/internal/pkg/pagination"

// ---------- 提交记录 ----------

type SubmissionCreateReq struct {
	FormID  uint64                 `json:"formId" binding:"required"`
	Data    map[string]interface{} `json:"data"`
	StoreID uint64                 `json:"storeId"`
	Remark  string                 `json:"remark"`
	Source  string                 `json:"source"`
}

type SubmissionQuery struct {
	FormID       uint64 `form:"formId"`
	EmployeeID   uint64 `form:"employeeId"`
	DeptID       uint64 `form:"deptId"`
	DeptPath     string `form:"deptPath"`
	StoreID      uint64 `form:"storeId"`
	Status       string `form:"status"`
	VerifyStatus string `form:"verifyStatus"`
	Keyword      string `form:"keyword"`
	StartDate    string `form:"startDate"`
	EndDate      string `form:"endDate"`
	FormType     string `form:"formType"`
	Mine         bool   `form:"mine"`
	pagination.Query
}

type VerifyReq struct {
	Remark string `json:"remark"`
}

// VerifyDeskQuery 核销台查询（按表单筛选 + 核销码/姓名/手机号/门店等关键字）
type VerifyDeskQuery struct {
	FormID       uint64 `form:"formId"`
	Keyword      string `form:"keyword"`
	VerifyStatus string `form:"verifyStatus"` // 默认 pending；传 all 表示不限
	StoreID      uint64 `form:"storeId"`
	pagination.Query
}

// VerifyFormOption 核销台可选表单
type VerifyFormOption struct {
	ID         uint64 `json:"id"`
	Title      string `json:"title"`
	VerifyMode string `json:"verifyMode"` // 生效中的核销模式
	Pending    int64  `json:"pending"`
}

type CancelReq struct {
	Reason string `json:"reason"`
}
