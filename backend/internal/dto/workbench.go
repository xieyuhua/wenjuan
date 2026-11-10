package dto

import (
	"formcenter/internal/model"
)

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
