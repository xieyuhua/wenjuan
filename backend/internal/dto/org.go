package dto

import "formcenter/internal/pkg/pagination"

// ---------- 组织架构 ----------

type DeptUpsertReq struct {
	ParentID       uint64 `json:"parentId"`
	Name           string `json:"name" binding:"required,max=100"`
	Code           string `json:"code"`
	EnterpriseCode string `json:"enterpriseCode"`
	LeaderID       uint64 `json:"leaderId"`
	Sort           int    `json:"sort"`
	Status         int8   `json:"status"`
	Remark         string `json:"remark"`
	WeComDeptID    int64  `json:"wecomDeptId"`
}

type EmployeeUpsertReq struct {
	Username       string `json:"username" binding:"required,max=64"`
	Password       string `json:"password"`
	Name           string `json:"name" binding:"required,max=64"`
	EmployeeNo     string `json:"employeeNo"`
	Mobile         string `json:"mobile"`
	Email          string `json:"email"`
	Avatar         string `json:"avatar"`
	DeptID         uint64 `json:"deptId"`
	Position       string `json:"position"`
	EnterpriseCode string `json:"enterpriseCode"`
	StoreID        uint64 `json:"storeId"`
	StoreCode      string `json:"storeCode"`
	PositionCode   string `json:"positionCode"`
	Role           string `json:"role" binding:"omitempty,oneof=super_admin admin manager user"`
	Status         *int8  `json:"status"`
}

type EmployeeQuery struct {
	Keyword      string `form:"keyword"`
	IDs          string `form:"ids"` // 逗号分隔的员工 ID，用于按 ID 回显已选人员
	DeptID       uint64 `form:"deptId"`
	DeptPath     string `form:"deptPath"`
	StoreID      uint64 `form:"storeId"`
	StoreCode    string `form:"storeCode"`
	PositionCode string `form:"positionCode"`
	Role         string `form:"role"`
	Status       *int8  `form:"status"`
	pagination.Query
}
