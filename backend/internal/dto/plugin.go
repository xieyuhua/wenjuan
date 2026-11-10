package dto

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
