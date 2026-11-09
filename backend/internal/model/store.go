package model

import "time"

// Store 门店（表单中支持下拉搜索选择）
// 关联规则：门店.门店编码 ↔ 门店人员.门店编码；门店.区域编码 ↔ 部门.区域编码（同一企业编码内）
type Store struct {
	ID             uint64    `gorm:"primaryKey" json:"id"`
	Code           string    `gorm:"size:64;index;not null" json:"code"`  // 门店编码
	EnterpriseCode string    `gorm:"size:64;index" json:"enterpriseCode"` // 企业编码
	AreaCode       string    `gorm:"size:64;index" json:"areaCode"`       // 区域编码（关联部门）
	Name           string    `gorm:"size:128;index;not null" json:"name"`
	ShortName      string    `gorm:"size:64" json:"shortName"`
	Region         string    `gorm:"size:64;index" json:"region"`
	Province       string    `gorm:"size:64" json:"province"`
	City           string    `gorm:"size:64" json:"city"`
	District       string    `gorm:"size:64" json:"district"`
	Address        string    `gorm:"size:255" json:"address"`
	Manager        string    `gorm:"size:64" json:"manager"`
	ManagerMobile  string    `gorm:"size:32" json:"managerMobile"`
	Phone          string    `gorm:"size:32" json:"phone"`
	DeptID         uint64    `gorm:"index;default:0" json:"deptId"`
	DeptName       string    `gorm:"size:100" json:"deptName"`
	Status         int8      `gorm:"not null;default:1;index" json:"status"`
	Sort           int       `gorm:"default:0" json:"sort"`
	Remark         string    `gorm:"size:255" json:"remark"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}
