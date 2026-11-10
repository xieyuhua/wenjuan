package model

import "time"

// 插件模块标识（业务模块做成可插拔：新增需求 = 新增一个模块，不影响已有模块）
const (
	PluginKeyForm  = "form"  // 表单中心：表单设计 / 待办表单 / 我的记录 / 核销台
	PluginKeyStore = "store" // 门店管理
	PluginKeyOrg   = "org"   // 组织架构
)

// 模块可见范围（与工作台入口一致）
const (
	PluginScopeAll      = "all"      // 全部成员
	PluginScopeDept     = "dept"     // 指定部门（含下级）
	PluginScopeEmployee = "employee" // 指定人员（按工号/账号）
)

// PluginModule 插件模块：一个模块 = 一组后台菜单 + 员工端入口 + 对应接口。
// 可见范围决定「哪些组织架构 / 部门 / 工号能用这个模块」；管理员与超管始终可用。
type PluginModule struct {
	ID          uint64    `gorm:"primaryKey" json:"id"`
	Key         string    `gorm:"size:64;uniqueIndex;not null" json:"key"`
	Name        string    `gorm:"size:64;not null" json:"name"`
	Icon        string    `gorm:"size:255" json:"icon"`
	Description string    `gorm:"size:255" json:"description"`
	Version     string    `gorm:"size:32" json:"version"`
	Sort        int       `gorm:"default:0" json:"sort"`
	Status      int8      `gorm:"not null;default:1;index" json:"status"`
	ScopeType   string    `gorm:"size:16;default:'all'" json:"scopeType"` // all / dept / employee
	ScopeDeptID string    `gorm:"size:512" json:"scopeDeptIds"`           // 可见部门 ID（逗号分隔，含下级）
	ScopeEmpIDs string    `gorm:"size:512" json:"scopeEmployeeIds"`       // 可见人员 ID（逗号分隔）
	Menus       string    `gorm:"type:text" json:"menus"`                 // 管理端菜单 JSON：[{path,title,icon,sort}]
	Builtin     bool      `gorm:"default:false" json:"builtin"`           // 内置模块（随系统发布）
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// IsEnabled 模块是否启用
func (p *PluginModule) IsEnabled() bool { return p.Status == StatusEnabled }
