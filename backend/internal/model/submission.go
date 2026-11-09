package model

import (
	"encoding/json"
	"time"
)

// 提交记录状态
const (
	SubmissionStatusSubmitted = "submitted" // 已提交
	SubmissionStatusVerified  = "verified"  // 已核销
	SubmissionStatusRejected  = "rejected"  // 已驳回
	SubmissionStatusCanceled  = "canceled"  // 已作废
)

// 核销状态
const (
	VerifyStatusNone     = "none"     // 非核销表单
	VerifyStatusPending  = "pending"  // 待核销
	VerifyStatusPassed   = "passed"   // 已核销
	VerifyStatusRejected = "rejected" // 已驳回
)

// FormSubmission 提交记录。冗余部门层级/门店/人员快照，保证导出时组织层级不丢失。
type FormSubmission struct {
	ID         uint64 `gorm:"primaryKey" json:"id"`
	FormID     uint64 `gorm:"index;not null" json:"formId"`
	FormTitle  string `gorm:"size:128" json:"formTitle"`
	FormType   string `gorm:"size:32" json:"formType"`
	EmployeeID uint64 `gorm:"index;not null" json:"employeeId"`

	// 提交人快照
	EmployeeName string `gorm:"size:64;index" json:"employeeName"`
	EmployeeNo   string `gorm:"size:64" json:"employeeNo"`
	Mobile       string `gorm:"size:32" json:"mobile"`

	// 组织层级快照（导出必带）
	DeptID    uint64 `gorm:"index;default:0" json:"deptId"`
	DeptPath  string `gorm:"size:255;index" json:"deptPath"`
	DeptNames string `gorm:"size:512" json:"deptNames"`  // 总公司/华东大区/上海一部
	DeptLevel int    `gorm:"default:0" json:"deptLevel"` // 部门层级深度
	DeptL1    string `gorm:"size:100" json:"deptL1"`
	DeptL2    string `gorm:"size:100" json:"deptL2"`
	DeptL3    string `gorm:"size:100" json:"deptL3"`
	DeptL4    string `gorm:"size:100" json:"deptL4"`
	DeptL5    string `gorm:"size:100" json:"deptL5"`

	// 门店快照
	StoreID   uint64 `gorm:"index;default:0" json:"storeId"`
	StoreName string `gorm:"size:128;index" json:"storeName"`

	Data JSONRaw `gorm:"type:mediumtext" json:"data"` // 表单填写内容 key -> value

	Status       string     `gorm:"size:32;not null;default:submitted;index" json:"status"`
	VerifyStatus string     `gorm:"size:32;not null;default:none;index" json:"verifyStatus"`
	VerifyCode   string     `gorm:"size:64;index" json:"verifyCode"`
	VerifyByID   uint64     `gorm:"default:0" json:"verifyById"`
	VerifyByName string     `gorm:"size:64" json:"verifyByName"`
	VerifyAt     *time.Time `json:"verifyAt"`
	VerifyRemark string     `gorm:"size:255" json:"verifyRemark"`
	VerifyTimes  int        `gorm:"default:0" json:"verifyTimes"`
	SubmitIP     string     `gorm:"size:64" json:"submitIp"`
	Source       string     `gorm:"size:32;default:web" json:"source"` // wecom | web
	Remark       string     `gorm:"size:255" json:"remark"`

	// 作废留痕（作废后前端明确展示「已作废」标识与作废人/时间/原因）
	CancelAt     *time.Time `json:"cancelAt"`
	CancelByID   uint64     `gorm:"default:0" json:"cancelById"`
	CancelByName string     `gorm:"size:64" json:"cancelByName"`
	CancelReason string     `gorm:"size:255" json:"cancelReason"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`

	// ---- 运行时计算字段，不入库（按当前登录人实时判定核销权限） ----
	CanVerify          bool   `gorm:"-" json:"canVerify"`
	VerifyDeniedReason string `gorm:"-" json:"verifyDeniedReason,omitempty"`
	EffectiveMode      string `gorm:"-" json:"effectiveVerifyMode,omitempty"`
}

// IsCanceled 记录是否已作废。
func (s *FormSubmission) IsCanceled() bool {
	return s.Status == SubmissionStatusCanceled
}

// StatusText 记录状态中文文案。
func (s *FormSubmission) StatusText() string {
	switch s.Status {
	case SubmissionStatusSubmitted:
		return "已提交"
	case SubmissionStatusVerified:
		return "已核销"
	case SubmissionStatusRejected:
		return "已驳回"
	case SubmissionStatusCanceled:
		return "已作废"
	default:
		return s.Status
	}
}

// VerifyStatusText 核销状态中文文案。
func (s *FormSubmission) VerifyStatusText() string {
	switch s.VerifyStatus {
	case VerifyStatusPending:
		return "待核销"
	case VerifyStatusPassed:
		return "已核销"
	case VerifyStatusRejected:
		return "已驳回"
	default:
		return "-"
	}
}

// Setting 系统设置（KV，含全局开关、装修配置）
type Setting struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	Group     string    `gorm:"column:group_name;size:64;index;not null" json:"group"`
	Key       string    `gorm:"column:item_key;size:64;uniqueIndex;not null" json:"key"`
	Value     string    `gorm:"type:text" json:"value"`
	ValueType string    `gorm:"size:16;default:string" json:"valueType"` // string|bool|int|json
	Remark    string    `gorm:"size:255" json:"remark"`
	UpdatedBy uint64    `gorm:"default:0" json:"updatedBy"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// OperationLog 后台操作日志
type OperationLog struct {
	ID           uint64    `gorm:"primaryKey" json:"id"`
	EmployeeID   uint64    `gorm:"index;default:0" json:"employeeId"`
	EmployeeName string    `gorm:"size:64" json:"employeeName"`
	Module       string    `gorm:"size:64;index" json:"module"`
	Action       string    `gorm:"size:64" json:"action"`
	Target       string    `gorm:"size:128" json:"target"`
	Detail       string    `gorm:"type:text" json:"detail"`
	IP           string    `gorm:"size:64" json:"ip"`
	CreatedAt    time.Time `json:"createdAt"`
}

// Attachment 上传附件（表单图标、图片字段）
type Attachment struct {
	ID         uint64    `gorm:"primaryKey" json:"id"`
	EmployeeID uint64    `gorm:"index;default:0" json:"employeeId"`
	FormID     uint64    `gorm:"index;default:0" json:"formId"`
	Filename   string    `gorm:"size:255" json:"filename"`
	StoredName string    `gorm:"size:255;index" json:"storedName"`
	URL        string    `gorm:"size:255" json:"url"`
	Size       int64     `json:"size"`
	Mime       string    `gorm:"size:128" json:"mime"`
	CreatedAt  time.Time `json:"createdAt"`
}

// jsonUnmarshal 内部统一 JSON 解析入口。
func jsonUnmarshal(data []byte, v interface{}) error {
	return json.Unmarshal(data, v)
}
