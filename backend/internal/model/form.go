package model

import (
	"strings"
	"time"
)

// 表单类型
const (
	FormTypeCollect = "collect" // 信息收集表
	FormTypeVerify  = "verify"  // 登记核销表
)

// 员工端「表单提交记录」的查看 / 导出范围（表单级，后台导出不受此限制）
const (
	RecordExportAll      = "all"      // 全部成员可查看并导出该表单记录
	RecordExportEmployee = "employee" // 仅指定工号可查看并导出该表单记录
	RecordExportDept     = "dept"     // 仅指定部门（含下级）+ 指定工号可查看并导出该表单记录
	RecordExportOff      = "off"      // 员工端不可查看 / 导出，仅后台可导出
)

// 核销模式（角色档 switch.verify_mode 与表单档双重开关，取更严格的一档）
// 宽松度：admin < self < peer < dept < all
const (
	VerifyModeFollow = ""      // 表单级：跟随全局
	VerifyModeAdmin  = "admin" // 仅后台管理员核销
	VerifyModeSelf   = "self"  // 提交人本人可核销（后台也可）
	VerifyModePeer   = "peer"  // 本人 + 同部门同事可核销（后台也可）
	VerifyModeDept   = "dept"  // 本人 + 本部门及下级可核销（部门/区域负责人）
	VerifyModeAll    = "all"   // 该表单全部记录可核销（仍受查看数据权限范围约束）
)

// IsValidVerifyMode 是否为合法核销模式。
func IsValidVerifyMode(m string) bool {
	switch m {
	case VerifyModeAdmin, VerifyModeSelf, VerifyModePeer, VerifyModeDept, VerifyModeAll:
		return true
	}
	return false
}

// FormField 表单字段定义（存于 forms.fields 的 JSON 中，后台可视化装修）
type FormField struct {
	Key          string        `json:"key"`                    // 字段标识，提交数据以此为准
	Label        string        `json:"label"`                  // 显示名称
	Type         string        `json:"type"`                   // text|textarea|number|select|multi_select|radio|checkbox|date|datetime|time|store|employee|phone|email|idcard|image|switch|rate
	Required     bool          `json:"required"`               // 是否必填
	Placeholder  string        `json:"placeholder"`            // 输入提示
	DefaultValue interface{}   `json:"defaultValue,omitempty"` // 默认值
	Options      []FieldOption `json:"options,omitempty"`      // 选项（select/radio/checkbox 等）
	Rules        FieldRules    `json:"rules,omitempty"`        // 校验规则
	Tip          string        `json:"tip,omitempty"`          // 字段说明
	Width        string        `json:"width,omitempty"`        // full | half
	ShowInList   bool          `json:"showInList"`             // 是否展示在记录列表
	Multiple     bool          `json:"multiple,omitempty"`     // 多选
	Sort         int           `json:"sort,omitempty"`         // 排序
}

// FieldOption 选项
type FieldOption struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// FieldRules 校验规则
type FieldRules struct {
	MinLen   int      `json:"minLen,omitempty"`
	MaxLen   int      `json:"maxLen,omitempty"`
	Min      *float64 `json:"min,omitempty"`
	Max      *float64 `json:"max,omitempty"`
	Regex    string   `json:"regex,omitempty"`
	Message  string   `json:"message,omitempty"`
	MaxCount int      `json:"maxCount,omitempty"` // 图片最大张数
}

// Form 表单定义。后台可创建/装修/开关/删除，前端按字段定义动态渲染。
type Form struct {
	ID          uint64 `gorm:"primaryKey" json:"id"`
	Code        string `gorm:"size:64;uniqueIndex;not null" json:"code"`
	Title       string `gorm:"size:128;not null" json:"title"`
	Subtitle    string `gorm:"size:255" json:"subtitle"` // 卡片副标题 / 一句话说明
	Type        string `gorm:"size:32;not null;default:collect;index" json:"type"`
	Description string `gorm:"type:text" json:"description"` // 表单顶部说明（支持换行）

	// ---- 装修相关 ----
	IconURL    string  `gorm:"size:255" json:"iconUrl"`               // 卡片图标
	IconBg     string  `gorm:"size:32" json:"iconBg"`                 // 图标底色 #RRGGBB
	CoverURL   string  `gorm:"size:255" json:"coverUrl"`              // 详情页头图
	ThemeColor string  `gorm:"size:32" json:"themeColor"`             // 该表单主题色
	Badge      string  `gorm:"size:32" json:"badge"`                  // 卡片角标文案，如 必填/新
	CardStyle  string  `gorm:"size:16;default:card" json:"cardStyle"` // card | flat
	Fields     JSONRaw `gorm:"type:mediumtext" json:"fields"`

	// ---- 开关与规则 ----
	Status           int8   `gorm:"not null;default:1;index" json:"status"` // 1 启用 0 停用
	NeedVerify       bool   `gorm:"not null;default:false" json:"needVerify"`
	VerifyMode       string `gorm:"size:16;not null;default:''" json:"verifyMode"` // 空=跟随全局；admin|self|peer|dept|all
	AllowMultiple    bool   `gorm:"not null;default:true" json:"allowMultiple"`
	MaxSubmitPerUser int    `gorm:"not null;default:0" json:"maxSubmitPerUser"`
	AllowSelfView    bool   `gorm:"not null;default:true" json:"allowSelfView"`
	AllowExport      bool   `gorm:"not null;default:true" json:"allowExport"`
	// 员工端「表单提交记录」：默认全部成员可查看 / 导出；可切换为仅指定工号/部门或关闭
	RecordExportMode    string     `gorm:"size:16;not null;default:'all'" json:"recordExportMode"`
	RecordExportEmpNos  JSONRaw    `gorm:"type:mediumtext" json:"recordExportEmpNos"`  // 指定工号数组（mode=employee/dept 时生效）
	RecordExportDeptIDs JSONRaw    `gorm:"type:mediumtext" json:"recordExportDeptIds"` // 指定部门 ID 数组（含下级，mode=dept 时生效）
	RequireStore        bool       `gorm:"not null;default:false" json:"requireStore"`
	AdminOnly           bool       `gorm:"not null;default:false" json:"adminOnly"` // 仅管理员可提交（如内部登记）
	ScopeDeptIDs        JSONRaw    `gorm:"type:mediumtext" json:"scopeDeptIds"`     // 可见部门ID数组，空=全员
	StartAt             *time.Time `json:"startAt"`
	EndAt               *time.Time `json:"endAt"`
	Sort                int        `gorm:"default:0;index" json:"sort"`
	CreatedBy           uint64     `gorm:"default:0" json:"createdBy"`
	CreatorName         string     `gorm:"size:64" json:"creatorName"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`

	// ---- 运行时计算字段，不入库 ----
	SubmissionCount int64 `gorm:"-" json:"submissionCount"` // 总提交数
	MySubCount      int64 `gorm:"-" json:"mySubCount"`      // 本人已提交数
	PendingCount    int64 `gorm:"-" json:"pendingCount"`    // 待核销数
}

// ParseFields 解析字段定义。
func (f *Form) ParseFields() ([]FormField, error) {
	fields := make([]FormField, 0)
	if len(f.Fields) == 0 {
		return fields, nil
	}
	if err := jsonUnmarshal(f.Fields, &fields); err != nil {
		return nil, err
	}
	return fields, nil
}

// IsVerify 是否核销类表单。
func (f *Form) IsVerify() bool { return f.Type == FormTypeVerify }

// RecordExportEmployeeNos 解析指定工号列表。
func (f *Form) RecordExportEmployeeNos() []string {
	if len(f.RecordExportEmpNos) == 0 {
		return nil
	}
	var out []string
	if err := jsonUnmarshal(f.RecordExportEmpNos, &out); err != nil {
		return nil
	}
	return out
}

// RecordExportDeptIDList 解析指定部门 ID 列表。
func (f *Form) RecordExportDeptIDList() []uint64 {
	if len(f.RecordExportDeptIDs) == 0 {
		return nil
	}
	var out []uint64
	if err := jsonUnmarshal(f.RecordExportDeptIDs, &out); err != nil {
		return nil
	}
	return out
}

// HasRecordExporter 指定工号是否在可查看 / 导出名单内（工号不区分大小写）。
func (f *Form) HasRecordExporter(employeeNo string) bool {
	no := strings.ToLower(strings.TrimSpace(employeeNo))
	if no == "" {
		return false
	}
	for _, it := range f.RecordExportEmployeeNos() {
		if strings.ToLower(strings.TrimSpace(it)) == no {
			return true
		}
	}
	return false
}

// IsOpen 当前是否可提交（开关 + 时间窗口）。
func (f *Form) IsOpen() bool {
	if f.Status != StatusEnabled {
		return false
	}
	now := time.Now()
	if f.StartAt != nil && now.Before(*f.StartAt) {
		return false
	}
	if f.EndAt != nil && now.After(*f.EndAt) {
		return false
	}
	return true
}
