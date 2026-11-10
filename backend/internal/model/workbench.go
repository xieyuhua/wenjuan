package model

import "time"

// 工作台入口打开方式
const (
	WorkbenchOpenBlank = "blank" // 新窗口打开（默认）
	WorkbenchOpenSelf  = "self"  // 当前窗口打开
)

// 工作台入口追加的授权参数（逗号分隔，可配置）默认值
const DefaultWorkbenchAuthFields = "userid,name,mobile,ts,sign"

// 工作台入口可见范围
const (
	WorkbenchScopeAll      = "all"      // 全部成员
	WorkbenchScopeDept     = "dept"     // 指定部门（含下级）
	WorkbenchScopeEmployee = "employee" // 指定人员
)

// WorkbenchCategory 工作台分类（类似企业微信工作台的分组，如「常用工具」「业务系统」）
type WorkbenchCategory struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:64;not null" json:"name"`
	Icon      string    `gorm:"size:255" json:"icon"` // 图片地址或 emoji
	Sort      int       `gorm:"default:0" json:"sort"`
	Status    int8      `gorm:"not null;default:1;index" json:"status"`
	Remark    string    `gorm:"size:255" json:"remark"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// WorkbenchApp 工作台入口（图标 + 地址；打开时自动在地址后追加授权参数）
type WorkbenchApp struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	CategoryID   uint64    `gorm:"index;not null" json:"categoryId"`
	CategoryName string    `gorm:"size:64" json:"categoryName"`
	ModuleKey    string    `gorm:"size:64;index" json:"moduleKey"` // 绑定插件模块（如 form），模块不可用时入口自动隐藏
	Name         string    `gorm:"size:64;not null" json:"name"`
	Icon         string    `gorm:"size:255" json:"icon"` // 图片地址或 emoji
	Color        string    `gorm:"size:16" json:"color"` // 图标底色，如 #1677ff
	URL          string    `gorm:"size:512;not null" json:"url"`
	OpenType     string    `gorm:"size:16;default:'blank'" json:"openType"`
	AuthFields   string    `gorm:"size:255" json:"authFields"`             // 追加的授权参数，默认 userid,name,mobile,ts,sign
	ScopeType    string    `gorm:"size:16;default:'all'" json:"scopeType"` // all / dept / employee
	ScopeDeptIDs string    `gorm:"size:512" json:"scopeDeptIds"`           // 可见部门 ID（逗号分隔，含下级）
	ScopeEmpIDs  string    `gorm:"size:512" json:"scopeEmployeeIds"`       // 可见人员 ID（逗号分隔）
	Sort         int       `gorm:"default:0" json:"sort"`
	Status       int8      `gorm:"not null;default:1;index" json:"status"`
	ClickCount   int64     `gorm:"default:0" json:"clickCount"`
	Remark       string    `gorm:"size:255" json:"remark"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// 是否可用（启用）
func (a *WorkbenchApp) IsEnabled() bool { return a.Status == StatusEnabled }

// 是否可用（启用）
func (c *WorkbenchCategory) IsEnabled() bool { return c.Status == StatusEnabled }
