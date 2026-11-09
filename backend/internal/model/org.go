package model

import (
	"strings"
	"time"
)

// 角色定义
const (
	RoleSuperAdmin = "super_admin" // 超级管理员：全部权限
	RoleAdmin      = "admin"       // 管理员：后台管理权限（可看全部部门）
	RoleManager    = "manager"     // 部门管理员：仅本部门及下级数据
	RoleUser       = "user"        // 普通员工
)

// IsValidRole 是否为合法角色编码。
func IsValidRole(role string) bool {
	switch role {
	case RoleSuperAdmin, RoleAdmin, RoleManager, RoleUser:
		return true
	}
	return false
}

// 状态
const (
	StatusDisabled int8 = 0
	StatusEnabled  int8 = 1
)

// 岗位固定编码（门店人员导入 / 导出时用于识别店长、区域经理等角色）
const (
	PositionCodeStoreManager = "STORE_MANAGER" // 店长
	PositionCodeAreaManager  = "AREA_MANAGER"  // 区域经理
)

// PositionAlias 固定编码的中文别名（导入时兼容中文写法）。
var PositionAlias = map[string]string{
	"STORE_MANAGER": PositionCodeStoreManager,
	"店长":            PositionCodeStoreManager,
	"DM":            PositionCodeStoreManager,
	"AREA_MANAGER":  PositionCodeAreaManager,
	"区域经理":          PositionCodeAreaManager,
	"大区经理":          PositionCodeAreaManager,
}

// NormalizePositionCode 把固定编码或其别名归一化为固定编码；无法识别返回空串。
func NormalizePositionCode(v string) string {
	v = strings.ToUpper(strings.TrimSpace(v))
	if v == "" {
		return ""
	}
	if code, ok := PositionAlias[v]; ok {
		return code
	}
	for alias, code := range PositionAlias {
		if strings.EqualFold(alias, v) {
			return code
		}
	}
	return ""
}

// PositionNameOf 固定编码对应的展示名称。
func PositionNameOf(code string) string {
	switch code {
	case PositionCodeStoreManager:
		return "店长"
	case PositionCodeAreaManager:
		return "区域经理"
	default:
		return ""
	}
}

// Department 部门（企业内部组织结构，支持多级）
type Department struct {
	ID             uint64        `gorm:"primaryKey" json:"id"`
	ParentID       uint64        `gorm:"index;not null;default:0" json:"parentId"`
	Name           string        `gorm:"size:100;not null" json:"name"`
	Code           string        `gorm:"size:64;index" json:"code"`
	EnterpriseCode string        `gorm:"size:64;index" json:"enterpriseCode"`            // 企业编码（企业特定标识）
	Path           string        `gorm:"size:255;index;not null;default:''" json:"path"` // /1/3/5/ 形式，根节点为 /1/
	Level          int           `gorm:"not null;default:1" json:"level"`
	LeaderID       uint64        `gorm:"default:0" json:"leaderId"`
	LeaderName     string        `gorm:"size:64" json:"leaderName"`
	Sort           int           `gorm:"default:0" json:"sort"`
	Status         int8          `gorm:"not null;default:1;index" json:"status"`
	WeComDeptID    int64         `gorm:"index;default:0" json:"wecomDeptId"`
	Remark         string        `gorm:"size:255" json:"remark"`
	CreatedAt      time.Time     `json:"createdAt"`
	UpdatedAt      time.Time     `json:"updatedAt"`
	Children       []*Department `gorm:"-" json:"children,omitempty"`
	MemberCount    int64         `gorm:"-" json:"memberCount"`
}

// Employee 员工（账号 + 企业微信身份 + 组织归属）
type Employee struct {
	ID           uint64  `gorm:"primaryKey" json:"id"`
	Username     string  `gorm:"size:64;not null;uniqueIndex" json:"username"`
	PasswordHash string  `gorm:"size:100" json:"-"`
	Name         string  `gorm:"size:64;not null" json:"name"`
	EmployeeNo   string  `gorm:"size:64;index" json:"employeeNo"`
	Mobile       string  `gorm:"size:32;index" json:"mobile"`
	Email        string  `gorm:"size:128" json:"email"`
	Avatar       string  `gorm:"size:255" json:"avatar"`
	WeComUserID  *string `gorm:"size:128;uniqueIndex" json:"wecomUserId"`
	DeptID       uint64  `gorm:"index;default:0" json:"deptId"`
	DeptName     string  `gorm:"size:100" json:"deptName"`
	DeptPath     string  `gorm:"size:255;index" json:"deptPath"`
	Position     string  `gorm:"size:64" json:"position"`
	// 门店人员关联：通过门店编码关联门店；岗位用固定编码标识（店长 / 区域经理）
	EnterpriseCode string     `gorm:"size:64;index" json:"enterpriseCode"`
	StoreID        uint64     `gorm:"index;default:0" json:"storeId"`
	StoreCode      string     `gorm:"size:64;index" json:"storeCode"`
	StoreName      string     `gorm:"size:128" json:"storeName"`
	PositionCode   string     `gorm:"size:32;index" json:"positionCode"`
	PositionName   string     `gorm:"size:64" json:"positionName"`
	Role           string     `gorm:"size:32;not null;default:user;index" json:"role"`
	Status         int8       `gorm:"not null;default:1;index" json:"status"`
	LastLoginAt    *time.Time `json:"lastLoginAt"`
	CreatedAt      time.Time  `json:"createdAt"`
	UpdatedAt      time.Time  `json:"updatedAt"`
}

// IsAdminLike 是否具备后台管理权限。
func (e *Employee) IsAdminLike() bool {
	return e.Role == RoleSuperAdmin || e.Role == RoleAdmin || e.Role == RoleManager
}

// IsSuperAdmin 是否超级管理员。
func (e *Employee) IsSuperAdmin() bool { return e.Role == RoleSuperAdmin }
