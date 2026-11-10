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
	RequireStore     *bool             `json:"requireStore"`
	AdminOnly        *bool             `json:"adminOnly"`
	ScopeDeptIDs     []uint64          `json:"scopeDeptIds"`
	StartAt          string            `json:"startAt"`
	EndAt            string            `json:"endAt"`
	Sort             int               `json:"sort"`
}

type FormStatusReq struct {
	Status int8 `json:"status"`
}

type FormQuery struct {
	Keyword string `form:"keyword"`
	Type    string `form:"type"`
	Status  *int8  `form:"status"`
	pagination.Query
}
