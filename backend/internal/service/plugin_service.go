package service

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/repository"
)

// PluginService 插件模块：模块列表、可见范围（组织架构 / 部门 / 工号）与访问校验。
// 设计目标：新需求 = 新增一个模块（后台可配可见范围），不动已有模块的交互与代码路径。
type PluginService struct {
	repos *repository.Repos
}

func NewPluginService(repos *repository.Repos) *PluginService {
	return &PluginService{repos: repos}
}

// Modules 当前登录人能看到的模块（启用 + 在可见范围内）。
func (s *PluginService) Modules(emp *model.Employee) ([]dto.PluginView, error) {
	list, err := s.repos.Plugin.List(true)
	if err != nil {
		return nil, err
	}
	paths, err := s.deptPathMap()
	if err != nil {
		return nil, err
	}
	out := make([]dto.PluginView, 0, len(list))
	for i := range list {
		m := &list[i]
		if !s.visibleTo(emp, m, paths) {
			continue
		}
		out = append(out, dto.PluginView{
			Key: m.Key, Name: m.Name, Icon: m.Icon, Description: m.Description,
			Version: m.Version, Sort: m.Sort, Menus: parsePluginMenus(m.Menus),
		})
	}
	return out, nil
}

// AdminList 后台模块列表（含停用、可见范围明细与管理端菜单）。
func (s *PluginService) AdminList() ([]dto.PluginAdminView, error) {
	list, err := s.repos.Plugin.List(false)
	if err != nil {
		return nil, err
	}
	out := make([]dto.PluginAdminView, 0, len(list))
	for i := range list {
		out = append(out, *pluginAdminView(&list[i]))
	}
	return out, nil
}

// Update 修改模块（启停、可见范围、名称图标等）。
// 返回与 AdminList 相同结构的视图（menus 解析为数组、scope* 字段名一致），供前端直接回显。
func (s *PluginService) Update(id uint64, req dto.PluginReq) (*dto.PluginAdminView, error) {
	m, err := s.repos.Plugin.Find(id)
	if err != nil {
		return nil, apperr.NotFound("模块不存在")
	}
	scopeType := normalizePluginScope(req.ScopeType)
	deptIDs := normalizeIDString(req.ScopeDeptIDs)
	empIDs := normalizeIDString(req.ScopeEmployeeIDs)
	switch scopeType {
	case model.PluginScopeDept:
		if deptIDs == "" {
			return nil, apperr.BadRequest("可见范围选择「指定部门」时，请至少勾选一个部门")
		}
		empIDs = ""
	case model.PluginScopeEmployee:
		if empIDs == "" {
			return nil, apperr.BadRequest("可见范围选择「指定人员」时，请至少选择一名成员")
		}
		deptIDs = ""
	default:
		deptIDs, empIDs = "", ""
	}
	if strings.TrimSpace(req.Name) != "" {
		m.Name = strings.TrimSpace(req.Name)
	}
	m.Icon = strings.TrimSpace(req.Icon)
	m.Description = strings.TrimSpace(req.Description)
	if v := strings.TrimSpace(req.Version); v != "" {
		m.Version = v
	}
	m.Sort = req.Sort
	m.Status = normalizeStatus(req.Status)
	m.ScopeType = scopeType
	m.ScopeDeptID = deptIDs
	m.ScopeEmpIDs = empIDs
	m.Menus = normalizePluginMenus(req.Menus)
	if err := s.repos.Plugin.Save(m); err != nil {
		return nil, err
	}
	return pluginAdminView(m), nil
}

// pluginAdminView 模块模型转后台视图（与 AdminList 保持同一结构）。
func pluginAdminView(m *model.PluginModule) *dto.PluginAdminView {
	return &dto.PluginAdminView{
		ID: m.ID, Key: m.Key, Name: m.Name, Icon: m.Icon, Description: m.Description,
		Version: m.Version, Sort: m.Sort, Status: m.Status,
		ScopeType: m.ScopeType, ScopeDeptIDs: m.ScopeDeptID, ScopeEmployeeIDs: m.ScopeEmpIDs,
		Menus: parsePluginMenus(m.Menus), Builtin: m.Builtin,
		CreatedAt: m.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: m.UpdatedAt.Format("2006-01-02 15:04:05"),
	}
}

// parsePluginMenus 解析模块的管理端菜单（存库为 JSON 字符串）。
func parsePluginMenus(raw string) []dto.PluginMenu {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return []dto.PluginMenu{}
	}
	var out []dto.PluginMenu
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return []dto.PluginMenu{}
	}
	if out == nil {
		out = []dto.PluginMenu{}
	}
	return out
}

// normalizePluginMenus 归一菜单：去空、路径必须 / 开头、按 path 去重、按 sort 排序，最多 20 条。
func normalizePluginMenus(in []dto.PluginMenu) string {
	seen := map[string]bool{}
	out := make([]dto.PluginMenu, 0, len(in))
	for _, it := range in {
		path := strings.TrimSpace(it.Path)
		title := strings.TrimSpace(it.Title)
		if path == "" && title == "" {
			continue
		}
		if !strings.HasPrefix(path, "/") || title == "" {
			continue
		}
		if seen[path] {
			continue
		}
		seen[path] = true
		out = append(out, dto.PluginMenu{
			Path: path, Title: title, Icon: strings.TrimSpace(it.Icon), Sort: it.Sort,
		})
		if len(out) >= 20 {
			break
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Sort < out[j].Sort })
	b, err := json.Marshal(out)
	if err != nil {
		return "[]"
	}
	return string(b)
}

// Allows 判断当前用户能否使用某个模块。
func (s *PluginService) Allows(emp *model.Employee, key string) bool {
	ok, _ := s.Check(emp, key)
	return ok
}

// Check 同 Allows，但返回不可用原因（用于接口 403 提示）。
func (s *PluginService) Check(emp *model.Employee, key string) (bool, string) {
	if emp == nil {
		return false, "登录状态已失效"
	}
	// 管理员 / 超管不受模块开关与可见范围限制（否则关掉模块后连后台都无法进入）
	if emp.Role == model.RoleSuperAdmin || emp.Role == model.RoleAdmin {
		return true, ""
	}
	m, err := s.repos.Plugin.FindByKey(key)
	if err != nil {
		// 模块未登记时按「未启用插件」处理，避免误拦住老功能
		return true, ""
	}
	if !m.IsEnabled() {
		return false, "「" + m.Name + "」模块已停用，请联系管理员"
	}
	paths, err := s.deptPathMap()
	if err != nil {
		return true, ""
	}
	if s.visibleTo(emp, m, paths) {
		return true, ""
	}
	return false, "你所在的部门 / 账号没有「" + m.Name + "」模块的使用权限，请联系管理员开通"
}

// visibleTo 可见范围判定：管理员与超管始终可用。
func (s *PluginService) visibleTo(emp *model.Employee, m *model.PluginModule, deptPaths map[uint64]string) bool {
	if emp == nil {
		return false
	}
	if emp.Role == model.RoleSuperAdmin || emp.Role == model.RoleAdmin {
		return true
	}
	switch normalizePluginScope(m.ScopeType) {
	case model.PluginScopeDept:
		ids := parseIntCSV(m.ScopeDeptID)
		if len(ids) == 0 {
			return true
		}
		for _, id := range ids {
			if id == emp.DeptID {
				return true
			}
			if p := strings.TrimSpace(deptPaths[id]); p != "" && strings.HasPrefix(emp.DeptPath, p) {
				return true
			}
		}
		return false
	case model.PluginScopeEmployee:
		ids := parseIntCSV(m.ScopeEmpIDs)
		if len(ids) == 0 {
			return true
		}
		for _, id := range ids {
			if id == emp.ID {
				return true
			}
		}
		return false
	default:
		return true
	}
}

func (s *PluginService) deptPathMap() (map[uint64]string, error) {
	depts, err := s.repos.Dept.ListAll()
	if err != nil {
		return nil, err
	}
	m := make(map[uint64]string, len(depts))
	for _, d := range depts {
		m[d.ID] = d.Path
	}
	return m, nil
}

// normalizePluginScope 归一模块可见范围类型。
func normalizePluginScope(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case model.PluginScopeDept:
		return model.PluginScopeDept
	case model.PluginScopeEmployee:
		return model.PluginScopeEmployee
	default:
		return model.PluginScopeAll
	}
}

func parseIntCSV(csv string) []uint64 {
	parts := strings.Split(csv, ",")
	out := make([]uint64, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if v, err := strconv.ParseUint(p, 10, 64); err == nil && v > 0 {
			out = append(out, v)
		}
	}
	return out
}

func normalizeIDString(csv string) string {
	ids := parseIntCSV(csv)
	if len(ids) == 0 {
		return ""
	}
	seen := map[uint64]bool{}
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, strconv.FormatUint(id, 10))
	}
	return strings.Join(out, ",")
}
