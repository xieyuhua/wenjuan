package dto

import (
	"formcenter/internal/model"
	"formcenter/internal/pkg/pagination"
)

// ---------- 表单 ----------

type FormUpsertReq struct {
	Title            string            `json:"title" binding:"required,max=128"`
	Subtitle         string            `json:"subtitle" binding:"max=255"`
	Type             string            `json:"type" binding:"required,oneof=collect verify"`
	Description      string            `json:"description"`
	IconURL          string            `json:"iconUrl"`
	IconBg           string            `json:"iconBg"`
	CoverURL         string            `json:"coverUrl"`
	ThemeColor       string            `json:"themeColor"`
	Badge            string            `json:"badge"`
	CardStyle        string            `json:"cardStyle"`
	Fields           []model.FormField `json:"fields"`
	Status           *int8             `json:"status"`
	NeedVerify       *bool             `json:"needVerify"`
	VerifyMode       string            `json:"verifyMode" binding:"omitempty,oneof=admin self peer dept all"`
	AllowMultiple    *bool             `json:"allowMultiple"`
	MaxSubmitPerUser *int              `json:"maxSubmitPerUser"`
	AllowSelfView    *bool             `json:"allowSelfView"`
	AllowExport      *bool             `json:"allowExport"`
	// 员工端「表单提交记录」查看 / 导出权限：all 全部成员 / employee 仅指定工号 / dept 指定部门(含下级)+指定工号 / off 关闭
	RecordExportMode    string   `json:"recordExportMode" binding:"omitempty,oneof=all employee dept off"`
	RecordExportEmpNos  []string `json:"recordExportEmpNos"`
	RecordExportDeptIDs []uint64 `json:"recordExportDeptIds"`
	RequireStore        *bool    `json:"requireStore"`
	AdminOnly           *bool    `json:"adminOnly"`
	ScopeDeptIDs        []uint64 `json:"scopeDeptIds"`
	StartAt             string   `json:"startAt"`
	EndAt               string   `json:"endAt"`
	Sort                int      `json:"sort"`
}

type FormStatusReq struct {
	Status int8 `json:"status"`
}

// ExportableFormOption 员工端可查看 / 导出记录的表单
type ExportableFormOption struct {
	ID              uint64 `json:"id"`
	Title           string `json:"title"`
	Type            string `json:"type"`
	SubmissionCount int64  `json:"submissionCount"`
}

// 员工端「表单提交记录」查询
type FormRecordsQuery struct {
	FormID uint64 `form:"formId" binding:"required"`
	pagination.Query
}

// 员工端「表单提交记录」导出（formId 为空 = 全部可导出表单，每个表单一个 Sheet）
type FormRecordsExportQuery struct {
	FormID uint64 `form:"formId"`
}

type FormQuery struct {
	Keyword string `form:"keyword"`
	Type    string `form:"type"`
	Status  *int8  `form:"status"`
	pagination.Query
}
