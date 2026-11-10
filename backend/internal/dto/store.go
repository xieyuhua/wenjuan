package dto

import "formcenter/internal/pkg/pagination"

// ---------- 门店 ----------

type StoreUpsertReq struct {
	Code           string `json:"code" binding:"required,max=64"`
	EnterpriseCode string `json:"enterpriseCode"`
	AreaCode       string `json:"areaCode"`
	Name           string `json:"name" binding:"required,max=128"`
	ShortName      string `json:"shortName"`
	Region         string `json:"region"`
	Province       string `json:"province"`
	City           string `json:"city"`
	District       string `json:"district"`
	Address        string `json:"address"`
	Manager        string `json:"manager"`
	ManagerMobile  string `json:"managerMobile"`
	Phone          string `json:"phone"`
	DeptID         uint64 `json:"deptId"`
	Status         int8   `json:"status"`
	Sort           int    `json:"sort"`
	Remark         string `json:"remark"`
}

type StoreQuery struct {
	Keyword  string `form:"keyword"`
	Region   string `form:"region"`
	AreaCode string `form:"areaCode"`
	Status   *int8  `form:"status"`
	DeptID   uint64 `form:"deptId"`
	pagination.Query
}
