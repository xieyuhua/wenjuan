package dto

import (
	"formcenter/internal/model"
	"formcenter/internal/pkg/pagination"
)

// ---------- 鉴权 ----------

type LoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type WeComMockLoginReq struct {
	UserID string `json:"userId"`
	Name   string `json:"name"`
	DeptID uint64 `json:"deptId"`
}

type ChangePasswordReq struct {
	OldPassword string `json:"oldPassword" binding:"required"`
	NewPassword string `json:"newPassword" binding:"required,min=6,max=32"`
}

type ProfileVO struct {
	ID           uint64   `json:"id"`
	Username     string   `json:"username"`
	Name         string   `json:"name"`
	Avatar       string   `json:"avatar"`
	Mobile       string   `json:"mobile"`
	EmployeeNo   string   `json:"employeeNo"`
	Position     string   `json:"position"`
	Role         string   `json:"role"`
	RoleName     string   `json:"roleName"`
	DeptID       uint64   `json:"deptId"`
	DeptName     string   `json:"deptName"`
	DeptPath     string   `json:"deptPath"`
	DeptFullName string   `json:"deptFullName"`
	DeptNames    []string `json:"deptNames"`
	IsAdmin      bool     `json:"isAdmin"`
	IsSuperAdmin bool     `json:"isSuperAdmin"`
}

type LoginResp struct {
	Token     string     `json:"token"`
	ExpiresAt string     `json:"expiresAt"`
	Profile   *ProfileVO `json:"profile"`
}

// ---------- 通用 ----------

type IDReq struct {
	ID uint64 `uri:"id" binding:"required,min=1"`
}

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

// ---------- 提交记录 ----------

type SubmissionCreateReq struct {
	FormID  uint64                 `json:"formId" binding:"required"`
	Data    map[string]interface{} `json:"data"`
	StoreID uint64                 `json:"storeId"`
	Remark  string                 `json:"remark"`
	Source  string                 `json:"source"`
}

type SubmissionQuery struct {
	FormID       uint64 `form:"formId"`
	EmployeeID   uint64 `form:"employeeId"`
	DeptID       uint64 `form:"deptId"`
	DeptPath     string `form:"deptPath"`
	StoreID      uint64 `form:"storeId"`
	Status       string `form:"status"`
	VerifyStatus string `form:"verifyStatus"`
	Keyword      string `form:"keyword"`
	StartDate    string `form:"startDate"`
	EndDate      string `form:"endDate"`
	FormType     string `form:"formType"`
	Mine         bool   `form:"mine"`
	pagination.Query
}

type VerifyReq struct {
	Remark string `json:"remark"`
}

// VerifyDeskQuery 核销台查询（按表单筛选 + 核销码/姓名/手机号/门店等关键字）
type VerifyDeskQuery struct {
	FormID       uint64 `form:"formId"`
	Keyword      string `form:"keyword"`
	VerifyStatus string `form:"verifyStatus"` // 默认 pending；传 all 表示不限
	StoreID      uint64 `form:"storeId"`
	pagination.Query
}

// VerifyFormOption 核销台可选表单
type VerifyFormOption struct {
	ID         uint64 `json:"id"`
	Title      string `json:"title"`
	VerifyMode string `json:"verifyMode"` // 生效中的核销模式
	Pending    int64  `json:"pending"`
}

type CancelReq struct {
	Reason string `json:"reason"`
}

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
	DeptID       uint64 `form:"deptId"`
	DeptPath     string `form:"deptPath"`
	StoreID      uint64 `form:"storeId"`
	StoreCode    string `form:"storeCode"`
	PositionCode string `form:"positionCode"`
	Role         string `form:"role"`
	Status       *int8  `form:"status"`
	pagination.Query
}

// ---------- 批量导入 / 导出核查 ----------

// ImportRowError 单行错误
type ImportRowError struct {
	Sheet string `json:"sheet"`
	Row   int    `json:"row"`
	Field string `json:"field,omitempty"`
	Value string `json:"value,omitempty"`
	Msg   string `json:"msg"`
}

// ImportSheetResult 单个 Sheet 的导入结果
type ImportSheetResult struct {
	Sheet     string `json:"sheet"`
	Total     int    `json:"total"`
	Created   int    `json:"created"`
	Updated   int    `json:"updated"`
	Unchanged int    `json:"unchanged"`
	Failed    int    `json:"failed"`
}

// ImportResult 统一导入结果（含核查明细）
type ImportResult struct {
	Sheets        []ImportSheetResult `json:"sheets"`
	Errors        []ImportRowError    `json:"errors"`
	DeptCreated   int                 `json:"deptCreated"`
	DeptUpdated   int                 `json:"deptUpdated"`
	StoreCreated  int                 `json:"storeCreated"`
	StoreUpdated  int                 `json:"storeUpdated"`
	MemberCreated int                 `json:"memberCreated"`
	MemberUpdated int                 `json:"memberUpdated"`
	LinkedStores  int                 `json:"linkedStores"`  // 成功按区域编码关联到部门的门店数
	LinkedMembers int                 `json:"linkedMembers"` // 成功按门店编码关联到门店的人员数
	ManagerFilled int                 `json:"managerFilled"` // 由门店人员回填店长的门店数
	DurationMs    int64               `json:"durationMs"`
}

// ---------- 设置 / 装修 ----------

type SettingItem struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value"`
}

type SettingsUpdateReq struct {
	Group string        `json:"group"`
	Items []SettingItem `json:"items" binding:"required,min=1"`
}

// Appearance 装修配置
type Appearance struct {
	SiteName     string `json:"siteName"`
	LogoURL      string `json:"logoUrl"`
	ThemeColor   string `json:"themeColor"`
	BannerURL    string `json:"bannerUrl"`
	Notice       string `json:"notice"`
	FooterText   string `json:"footerText"`
	CardColumns  int    `json:"cardColumns"`
	CardRadius   int    `json:"cardRadius"`
	BgColor      string `json:"bgColor"`
	ShowNotice   bool   `json:"showNotice"`
	ShowSearch   bool   `json:"showSearch"`
	HomeTitle    string `json:"homeTitle"`
	HomeSubtitle string `json:"homeSubtitle"`
}

// Stats 后台首页统计
type Stats struct {
	FormCount       int64          `json:"formCount"`
	SubmissionCount int64          `json:"submissionCount"`
	TodayCount      int64          `json:"todayCount"`
	PendingCount    int64          `json:"pendingCount"`
	EmployeeCount   int64          `json:"employeeCount"`
	StoreCount      int64          `json:"storeCount"`
	Trend           []TrendPoint   `json:"trend"`
	ByForm          []FormStatItem `json:"byForm"`
	ByDept          []KeyValueItem `json:"byDept"`
}

type TrendPoint struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
}

type FormStatItem struct {
	FormID  uint64 `json:"formId"`
	Title   string `json:"title"`
	Type    string `json:"type"`
	Count   int64  `json:"count"`
	Pending int64  `json:"pending"`
}

type KeyValueItem struct {
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

// LogQuery 操作日志查询
type LogQuery struct {
	Keyword string `form:"keyword"`
	Module  string `form:"module"`
	pagination.Query
}

// ---------- 工作台（首页） ----------

// WorkbenchCategoryReq 分类请求体
type WorkbenchCategoryReq struct {
	Name   string `json:"name" binding:"required,max=64"`
	Icon   string `json:"icon" binding:"max=255"`
	Sort   int    `json:"sort"`
	Status int8   `json:"status"`
	Remark string `json:"remark" binding:"max=255"`
}

// WorkbenchAppReq 入口请求体
type WorkbenchAppReq struct {
	CategoryID       uint64 `json:"categoryId" binding:"required"`
	Name             string `json:"name" binding:"required,max=64"`
	Icon             string `json:"icon" binding:"max=255"`
	Color            string `json:"color" binding:"max=16"`
	URL              string `json:"url" binding:"required,max=512"`
	OpenType         string `json:"openType" binding:"max=16"`
	ModuleKey        string `json:"moduleKey" binding:"max=64"`
	AuthFields       string `json:"authFields" binding:"max=255"`
	ScopeType        string `json:"scopeType" binding:"max=16"`
	ScopeDeptIDs     string `json:"scopeDeptIds" binding:"max=512"`
	ScopeEmployeeIDs string `json:"scopeEmployeeIds" binding:"max=512"`
	Sort             int    `json:"sort"`
	Status           int8   `json:"status"`
	Remark           string `json:"remark" binding:"max=255"`
}

// WorkbenchSortItem 拖动排序项（id + 新排序 + 可选新分类）
type WorkbenchSortItem struct {
	ID         uint64 `json:"id" binding:"required"`
	Sort       int    `json:"sort"`
	CategoryID uint64 `json:"categoryId"`
}

// WorkbenchGroup 员工端分组（分类 + 其下入口）
type WorkbenchGroup struct {
	ID   uint64               `json:"id"`
	Name string               `json:"name"`
	Icon string               `json:"icon"`
	Sort int                  `json:"sort"`
	Apps []model.WorkbenchApp `json:"apps"`
}

// WorkbenchAdminData 后台管理数据（含停用项）
type WorkbenchAdminData struct {
	Categories []model.WorkbenchCategory `json:"categories"`
	Apps       []model.WorkbenchApp      `json:"apps"`
}

// WorkbenchOpenResp 打开入口的响应（已追加授权参数）
type WorkbenchOpenResp struct {
	ID       uint64 `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	OpenType string `json:"openType"`
	AuthPart string `json:"authPart"` // 追加的授权参数（便于前端提示/排查）
}

// PluginMenu 模块的管理端菜单项（左侧二级菜单）
type PluginMenu struct {
	Path  string `json:"path"`
	Title string `json:"title"`
	Icon  string `json:"icon"`
	Sort  int    `json:"sort"`
}

// PluginView 员工端可见的插件模块
type PluginView struct {
	Key         string       `json:"key"`
	Name        string       `json:"name"`
	Icon        string       `json:"icon"`
	Description string       `json:"description"`
	Version     string       `json:"version"`
	Sort        int          `json:"sort"`
	Menus       []PluginMenu `json:"menus"`
}

// PluginAdminView 后台模块列表项（含开关、可见范围与菜单）
type PluginAdminView struct {
	ID               uint64       `json:"id"`
	Key              string       `json:"key"`
	Name             string       `json:"name"`
	Icon             string       `json:"icon"`
	Description      string       `json:"description"`
	Version          string       `json:"version"`
	Sort             int          `json:"sort"`
	Status           int8         `json:"status"`
	ScopeType        string       `json:"scopeType"`
	ScopeDeptIDs     string       `json:"scopeDeptIds"`
	ScopeEmployeeIDs string       `json:"scopeEmployeeIds"`
	Menus            []PluginMenu `json:"menus"`
	Builtin          bool         `json:"builtin"`
	CreatedAt        string       `json:"createdAt"`
	UpdatedAt        string       `json:"updatedAt"`
}

// PluginReq 模块维护请求（后台）
type PluginReq struct {
	Name             string       `json:"name"`
	Icon             string       `json:"icon"`
	Description      string       `json:"description"`
	Version          string       `json:"version"`
	Sort             int          `json:"sort"`
	Status           int8         `json:"status"`
	ScopeType        string       `json:"scopeType" binding:"omitempty,oneof=all dept employee"`
	ScopeDeptIDs     string       `json:"scopeDeptIds"`
	ScopeEmployeeIDs string       `json:"scopeEmployeeIds"`
	Menus            []PluginMenu `json:"menus"`
}

// ---------- 门店预约与排班（插件 booking） ----------

// BookingShiftQuery 排班列表查询
type BookingShiftQuery struct {
	StoreID  uint64 `form:"storeId"`
	Date     string `form:"date"`
	DateFrom string `form:"dateFrom"`
	DateTo   string `form:"dateTo"`
	Status   *int8  `form:"status"`
	pagination.Query
}

// BookingShiftReq 新增 / 编辑排班
type BookingShiftReq struct {
	StoreID   uint64 `json:"storeId"`
	ShiftDate string `json:"shiftDate"`
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	Capacity  int    `json:"capacity"`
	Status    *int8  `json:"status"`
	Remark    string `json:"remark"`
}

// BookingSlot 批量生成用的时段
type BookingSlot struct {
	StartTime string `json:"startTime"`
	EndTime   string `json:"endTime"`
	Capacity  int    `json:"capacity"`
}

// BookingBulkReq 批量生成排班
type BookingBulkReq struct {
	StoreIDs []uint64      `json:"storeIds"`
	DateFrom string        `json:"dateFrom"`
	DateTo   string        `json:"dateTo"`
	Weekdays []int         `json:"weekdays"`
	Slots    []BookingSlot `json:"slots"`
	Remark   string        `json:"remark"`
}

// BookingOrderQuery 预约记录查询
type BookingOrderQuery struct {
	StoreID  uint64 `form:"storeId"`
	ShiftID  uint64 `form:"shiftId"`
	Status   string `form:"status"`
	DateFrom string `form:"dateFrom"`
	DateTo   string `form:"dateTo"`
	Keyword  string `form:"keyword"`
	pagination.Query
}

// BookingCreateReq 员工端提交预约
type BookingCreateReq struct {
	ShiftID uint64 `json:"shiftId" binding:"required"`
	Remark  string `json:"remark"`
}

// BookingCancelReq 取消预约
type BookingCancelReq struct {
	Reason string `json:"reason"`
}

// ShiftImportRow 排班导入的问题行
type ShiftImportRow struct {
	Row       int    `json:"row"`
	StoreCode string `json:"storeCode"`
	Date      string `json:"date"`
	Slot      string `json:"slot"`
	Message   string `json:"message"`
}

// ShiftImportResult 排班导入结果
type ShiftImportResult struct {
	Total      int              `json:"total"`
	Created    int              `json:"created"`
	Unchanged  int              `json:"unchanged"`
	Failed     int              `json:"failed"`
	DurationMs int64            `json:"durationMs"`
	Errors     []ShiftImportRow `json:"errors"`
}

// BookingStoreView 员工端可选门店
type BookingStoreView struct {
	ID   uint64 `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
	City string `json:"city"`
}
