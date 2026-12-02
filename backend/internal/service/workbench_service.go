package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"formcenter/internal/config"
	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/repository"
)

// WorkbenchService 工作台（员工端首页）：分类 + 入口 + 打开时追加授权参数。
type WorkbenchService struct {
	repos   *repository.Repos
	cfg     *config.Config
	org     *OrgService
	plugins *PluginService
}

func NewWorkbenchService(repos *repository.Repos, cfg *config.Config, org *OrgService, plugins *PluginService) *WorkbenchService {
	return &WorkbenchService{repos: repos, cfg: cfg, org: org, plugins: plugins}
}

// ---------- 员工端 ----------

// Boards 员工端工作台：启用分类 + 其下启用的、对该员工可见的入口。
// 可见范围：管理员/超管始终全部可见；其余按入口的 scopeType（全部成员 / 指定部门含下级 / 指定人员）过滤。
func (s *WorkbenchService) Boards(emp *model.Employee) ([]dto.WorkbenchGroup, error) {
	cats, err := s.repos.Workbench.Categories(true)
	if err != nil {
		return nil, err
	}
	apps, err := s.repos.Workbench.Apps(true, "")
	if err != nil {
		return nil, err
	}
	deptPaths, err := s.deptPathMap()
	if err != nil {
		return nil, err
	}
	byCat := make(map[uint64][]model.WorkbenchApp, len(cats))
	for _, a := range apps {
		if !s.visibleTo(emp, &a, deptPaths) {
			continue
		}
		// 绑定到插件模块的入口：模块被停用或当前人不在模块可见范围时同样隐藏
		if a.ModuleKey != "" && !s.plugins.Allows(emp, a.ModuleKey) {
			continue
		}
		a.CategoryName = categoryNameOf(cats, a.CategoryID, a.CategoryName)
		byCat[a.CategoryID] = append(byCat[a.CategoryID], a)
	}
	groups := make([]dto.WorkbenchGroup, 0, len(cats))
	for _, c := range cats {
		list := byCat[c.ID]
		if len(list) == 0 {
			continue // 没有可见入口的分类不展示
		}
		groups = append(groups, dto.WorkbenchGroup{ID: c.ID, Name: c.Name, Icon: c.Icon, Sort: c.Sort, Apps: list})
	}
	return groups, nil
}

// deptPathMap 部门 ID → 层级路径（用于按部门可见范围匹配下级）。
func (s *WorkbenchService) deptPathMap() (map[uint64]string, error) {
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

// visibleTo 判断入口对当前员工是否可见。
func (s *WorkbenchService) visibleTo(emp *model.Employee, a *model.WorkbenchApp, deptPaths map[uint64]string) bool {
	if emp == nil {
		return false
	}
	// 管理员 / 超管：全部可见
	if emp.Role == model.RoleSuperAdmin || emp.Role == model.RoleAdmin {
		return true
	}
	switch normalizeScopeType(a.ScopeType) {
	case model.WorkbenchScopeDept:
		ids := parseIntList(a.ScopeDeptIDs)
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
	case model.WorkbenchScopeEmployee:
		ids := parseIntList(a.ScopeEmpIDs)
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

func parseIntList(csv string) []uint64 {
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

// normalizeScopeType 归一可见范围类型（非法值按全部成员）。
func normalizeScopeType(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case model.WorkbenchScopeDept:
		return model.WorkbenchScopeDept
	case model.WorkbenchScopeEmployee:
		return model.WorkbenchScopeEmployee
	default:
		return model.WorkbenchScopeAll
	}
}

// normalizeIDCSV 归一逗号 ID 串（去空、去重、只保留数字）。
func normalizeIDCSV(csv string) string {
	ids := parseIntList(csv)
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

// applyScope 归一并写入入口的可见范围：指定部门 / 指定人员方式必须至少选一个。
func applyScope(a *model.WorkbenchApp, req dto.WorkbenchAppReq) error {
	scope := normalizeScopeType(req.ScopeType)
	deptIDs := normalizeIDCSV(req.ScopeDeptIDs)
	empIDs := normalizeIDCSV(req.ScopeEmployeeIDs)
	switch scope {
	case model.WorkbenchScopeDept:
		if deptIDs == "" {
			return apperr.BadRequest("可见范围选择「指定部门」时，请至少勾选一个部门")
		}
		empIDs = ""
	case model.WorkbenchScopeEmployee:
		if empIDs == "" {
			return apperr.BadRequest("可见范围选择「指定人员」时，请至少选择一名成员")
		}
		deptIDs = ""
	default:
		deptIDs, empIDs = "", ""
	}
	a.ScopeType = scope
	a.ScopeDeptIDs = deptIDs
	a.ScopeEmpIDs = empIDs
	return nil
}

// Open 生成入口的最终地址：支持 {userid} 等占位符替换，并自动在地址后追加授权参数。
func (s *WorkbenchService) Open(emp *model.Employee, appID uint64) (*dto.WorkbenchOpenResp, error) {
	app, err := s.repos.Workbench.FindApp(appID)
	if err != nil {
		return nil, apperr.NotFound("入口不存在")
	}
	if !app.IsEnabled() {
		return nil, apperr.BadRequest("该入口已停用")
	}
	if cat, err := s.repos.Workbench.FindCategory(app.CategoryID); err == nil && !cat.IsEnabled() {
		return nil, apperr.BadRequest("该入口所属分类已停用")
	}
	// 与工作台列表同一套可见范围 / 模块门禁校验，避免绕过列表直接打开受限入口
	deptPaths, err := s.deptPathMap()
	if err != nil {
		return nil, err
	}
	if !s.visibleTo(emp, app, deptPaths) {
		return nil, apperr.Forbidden("你没有该入口的访问权限")
	}
	if app.ModuleKey != "" && !s.plugins.Allows(emp, app.ModuleKey) {
		return nil, apperr.Forbidden("该入口所属模块不可用，请联系管理员")
	}
	finalURL, authPart := s.buildOpenURL(app, emp)
	if err := s.repos.Workbench.IncrAppClick(app.ID); err != nil {
		// 计数失败不影响打开
		_ = err
	}
	return &dto.WorkbenchOpenResp{
		ID: app.ID, Name: app.Name, URL: finalURL, OpenType: app.OpenType, AuthPart: authPart,
	}, nil
}

// buildOpenURL 拼装最终地址。规则：
//  1. 地址里的 {userid} {name} {mobile} {dept} {deptid} 占位符先做替换；
//  2. 再按 authFields（默认 userid,name,mobile,ts,sign）追加查询参数，已有同名参数会被覆盖；
//  3. sign = HMAC-SHA256(userid|ts, JWT_SECRET) 前 32 位，供目标系统校验来源。
func (s *WorkbenchService) buildOpenURL(app *model.WorkbenchApp, emp *model.Employee) (string, string) {
	userID := workbenchUserID(emp)
	ts := strconv.FormatInt(time.Now().Unix(), 10)
	sign := s.signParam(userID, ts)

	raw := strings.TrimSpace(app.URL)
	replacer := strings.NewReplacer(
		"{userid}", url.QueryEscape(userID),
		"{name}", url.QueryEscape(emp.Name),
		"{mobile}", url.QueryEscape(emp.Mobile),
		"{dept}", url.QueryEscape(emp.DeptName),
		"{deptid}", strconv.FormatUint(emp.DeptID, 10),
	)
	raw = replacer.Replace(raw)

	// 站内地址（以 / 开头）不需要追加授权参数：SPA 直接从本地 token 取登录态
	if strings.HasPrefix(raw, "/") {
		return raw, ""
	}

	fields := splitAuthFields(app.AuthFields)
	params := url.Values{}
	for _, f := range fields {
		switch f {
		case "userid":
			params.Set("userid", userID)
		case "name":
			params.Set("name", emp.Name)
		case "mobile":
			params.Set("mobile", emp.Mobile)
		case "dept":
			params.Set("dept", emp.DeptName)
		case "deptid":
			params.Set("deptid", strconv.FormatUint(emp.DeptID, 10))
		case "ts":
			params.Set("ts", ts)
		case "sign":
			params.Set("sign", sign)
		}
	}

	authPart := params.Encode()
	if authPart == "" {
		return raw, ""
	}

	u, err := url.Parse(raw)
	if err != nil {
		sep := "?"
		if strings.Contains(raw, "?") {
			sep = "&"
		}
		return raw + sep + authPart, authPart
	}
	q := u.Query()
	for k, v := range params {
		q[k] = v
	}
	u.RawQuery = q.Encode()
	return u.String(), authPart
}

// signParam HMAC-SHA256 签名（前 32 位十六进制），目标系统可用同一 secret 校验。
func (s *WorkbenchService) signParam(userID, ts string) string {
	secret := ""
	if s.cfg != nil {
		secret = s.cfg.JWT.Secret
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(userID + "|" + ts))
	return hex.EncodeToString(mac.Sum(nil))[:32]
}

// ---------- 后台管理 ----------

func (s *WorkbenchService) AdminList(keyword string) (*dto.WorkbenchAdminData, error) {
	cats, err := s.repos.Workbench.Categories(false)
	if err != nil {
		return nil, err
	}
	apps, err := s.repos.Workbench.Apps(false, keyword)
	if err != nil {
		return nil, err
	}
	if cats == nil {
		cats = []model.WorkbenchCategory{}
	}
	if apps == nil {
		apps = []model.WorkbenchApp{}
	}
	for i := range apps {
		apps[i].CategoryName = categoryNameOf(cats, apps[i].CategoryID, apps[i].CategoryName)
	}
	return &dto.WorkbenchAdminData{Categories: cats, Apps: apps}, nil
}

func (s *WorkbenchService) CreateCategory(req dto.WorkbenchCategoryReq) (*model.WorkbenchCategory, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, apperr.BadRequest("分类名称不能为空")
	}
	c := &model.WorkbenchCategory{
		Name: name, Icon: strings.TrimSpace(req.Icon), Sort: req.Sort,
		Status: normalizeStatus(req.Status), Remark: strings.TrimSpace(req.Remark),
	}
	if err := s.repos.Workbench.CreateCategory(c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *WorkbenchService) UpdateCategory(id uint64, req dto.WorkbenchCategoryReq) (*model.WorkbenchCategory, error) {
	c, err := s.repos.Workbench.FindCategory(id)
	if err != nil {
		return nil, apperr.NotFound("分类不存在")
	}
	c.Name = strings.TrimSpace(req.Name)
	c.Icon = strings.TrimSpace(req.Icon)
	c.Sort = req.Sort
	c.Status = normalizeStatus(req.Status)
	c.Remark = strings.TrimSpace(req.Remark)
	if err := s.repos.Workbench.SaveCategory(c); err != nil {
		return nil, err
	}
	// 分类改名后同步入口上的分类名快照
	if apps, err := s.repos.Workbench.Apps(false, ""); err == nil {
		for i := range apps {
			if apps[i].CategoryID == c.ID && apps[i].CategoryName != c.Name {
				apps[i].CategoryName = c.Name
				_ = s.repos.Workbench.SaveApp(&apps[i])
			}
		}
	}
	return c, nil
}

func (s *WorkbenchService) DeleteCategory(id uint64) error {
	if _, err := s.repos.Workbench.FindCategory(id); err != nil {
		return apperr.NotFound("分类不存在")
	}
	n, err := s.repos.Workbench.CountAppsByCategory(id)
	if err != nil {
		return err
	}
	if n > 0 {
		return apperr.Conflict("该分类下还有 %d 个入口，请先移动或删除", n)
	}
	return s.repos.Workbench.DeleteCategory(id)
}

func (s *WorkbenchService) CreateApp(req dto.WorkbenchAppReq) (*model.WorkbenchApp, error) {
	cat, err := s.repos.Workbench.FindCategory(req.CategoryID)
	if err != nil {
		return nil, apperr.BadRequest("所属分类不存在")
	}
	name, rawURL, err := normalizeAppNameURL(req)
	if err != nil {
		return nil, err
	}
	a := &model.WorkbenchApp{
		CategoryID: cat.ID, CategoryName: cat.Name, Name: name,
		Icon: strings.TrimSpace(req.Icon), Color: strings.TrimSpace(req.Color), URL: rawURL,
		OpenType: normalizeOpenType(req.OpenType), AuthFields: normalizeAuthFields(req.AuthFields),
		ModuleKey: strings.TrimSpace(req.ModuleKey),
		Sort:      req.Sort, Status: normalizeStatus(req.Status), Remark: strings.TrimSpace(req.Remark),
	}
	if err := applyScope(a, req); err != nil {
		return nil, err
	}
	if err := s.repos.Workbench.CreateApp(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *WorkbenchService) UpdateApp(id uint64, req dto.WorkbenchAppReq) (*model.WorkbenchApp, error) {
	a, err := s.repos.Workbench.FindApp(id)
	if err != nil {
		return nil, apperr.NotFound("入口不存在")
	}
	cat, err := s.repos.Workbench.FindCategory(req.CategoryID)
	if err != nil {
		return nil, apperr.BadRequest("所属分类不存在")
	}
	name, rawURL, err := normalizeAppNameURL(req)
	if err != nil {
		return nil, err
	}
	a.CategoryID = cat.ID
	a.CategoryName = cat.Name
	a.Name = name
	a.Icon = strings.TrimSpace(req.Icon)
	a.Color = strings.TrimSpace(req.Color)
	a.URL = rawURL
	a.OpenType = normalizeOpenType(req.OpenType)
	a.AuthFields = normalizeAuthFields(req.AuthFields)
	a.ModuleKey = strings.TrimSpace(req.ModuleKey)
	a.Sort = req.Sort
	a.Status = normalizeStatus(req.Status)
	a.Remark = strings.TrimSpace(req.Remark)
	if err := applyScope(a, req); err != nil {
		return nil, err
	}
	if err := s.repos.Workbench.SaveApp(a); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *WorkbenchService) DeleteApp(id uint64) error {
	if _, err := s.repos.Workbench.FindApp(id); err != nil {
		return apperr.NotFound("入口不存在")
	}
	return s.repos.Workbench.DeleteApp(id)
}

// SortApps 拖动排序（可跨分类）。
func (s *WorkbenchService) SortApps(items []dto.WorkbenchSortItem) error {
	for _, it := range items {
		if it.ID == 0 {
			continue
		}
		if err := s.repos.Workbench.UpdateAppSort(it.ID, it.CategoryID, it.Sort); err != nil {
			return err
		}
	}
	return nil
}

// SortCategories 分类拖动排序。
func (s *WorkbenchService) SortCategories(items []dto.WorkbenchSortItem) error {
	for _, it := range items {
		if it.ID == 0 {
			continue
		}
		if err := s.repos.Workbench.UpdateCategorySort(it.ID, it.Sort); err != nil {
			return err
		}
	}
	return nil
}

// ---------- 内部工具 ----------

func normalizeAppNameURL(req dto.WorkbenchAppReq) (string, string, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return "", "", apperr.BadRequest("入口名称不能为空")
	}
	rawURL := strings.TrimSpace(req.URL)
	if rawURL == "" {
		return "", "", apperr.BadRequest("入口地址不能为空")
	}
	low := strings.ToLower(rawURL)
	if strings.HasPrefix(low, "javascript:") || strings.HasPrefix(low, "data:") {
		return "", "", apperr.BadRequest("入口地址不允许使用 javascript:/data: 协议")
	}
	if !strings.HasPrefix(low, "http://") && !strings.HasPrefix(low, "https://") && !strings.HasPrefix(rawURL, "/") {
		return "", "", apperr.BadRequest("入口地址需以 http://、https:// 或 / 开头")
	}
	return name, rawURL, nil
}

func normalizeStatus(v int8) int8 {
	if v == model.StatusDisabled {
		return model.StatusDisabled
	}
	return model.StatusEnabled
}

func normalizeOpenType(v string) string {
	if strings.EqualFold(strings.TrimSpace(v), model.WorkbenchOpenSelf) {
		return model.WorkbenchOpenSelf
	}
	return model.WorkbenchOpenBlank
}

// normalizeAuthFields 校验并归一授权参数名（空则用默认值）。
func normalizeAuthFields(v string) string {
	fields := splitAuthFields(v)
	if len(fields) == 0 {
		return model.DefaultWorkbenchAuthFields
	}
	return strings.Join(fields, ",")
}

func splitAuthFields(v string) []string {
	raw := strings.TrimSpace(v)
	if raw == "" {
		raw = model.DefaultWorkbenchAuthFields
	}
	allow := map[string]bool{"userid": true, "name": true, "mobile": true, "dept": true, "deptid": true, "ts": true, "sign": true}
	seen := map[string]bool{}
	out := make([]string, 0, 5)
	for _, p := range strings.Split(raw, ",") {
		f := strings.ToLower(strings.TrimSpace(p))
		if f == "" || !allow[f] || seen[f] {
			continue
		}
		seen[f] = true
		out = append(out, f)
	}
	sort.Strings(out)
	return out
}

// workbenchUserID 传给第三方系统的授权 ID：优先工号，其次用户名（企业微信 UserID 即工号）。
func workbenchUserID(emp *model.Employee) string {
	if emp == nil {
		return ""
	}
	if v := strings.TrimSpace(emp.EmployeeNo); v != "" {
		return v
	}
	return strings.TrimSpace(emp.Username)
}

func categoryNameOf(cats []model.WorkbenchCategory, id uint64, fallback string) string {
	for _, c := range cats {
		if c.ID == id {
			return c.Name
		}
	}
	return fallback
}
