package service

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"golang.org/x/crypto/bcrypt"

	"formcenter/internal/config"
	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/repository"
)

// OrgService 组织架构（部门 / 员工 / 企业微信通讯录同步）
type OrgService struct {
	repos *repository.Repos
	cfg   *config.Config
	wecom WeComClient

	syncMu  sync.Mutex    // 通讯录同步任务锁
	syncJob *SyncProgress // 最近一次同步任务快照
}

func NewOrgService(repos *repository.Repos, cfg *config.Config, wecom WeComClient) *OrgService {
	return &OrgService{repos: repos, cfg: cfg, wecom: wecom}
}

// DeptSnapshot 部门层级快照（用于提交记录/导出）
type DeptSnapshot struct {
	DeptID uint64
	Name   string
	Path   string
	Names  []string
}

// ---------- 部门 ----------

// Tree 返回部门树。
func (s *OrgService) Tree(onlyEnabled bool) ([]*model.Department, error) {
	var list []model.Department
	var err error
	if onlyEnabled {
		list, err = s.repos.Dept.ListEnabled()
	} else {
		list, err = s.repos.Dept.ListAll()
	}
	if err != nil {
		return nil, err
	}
	counts, err := s.repos.Employee.CountByDept()
	if err == nil {
		for i := range list {
			list[i].MemberCount = counts[list[i].ID]
		}
	}
	return buildTree(list), nil
}

func buildTree(list []model.Department) []*model.Department {
	nodes := make(map[uint64]*model.Department, len(list))
	for i := range list {
		d := list[i]
		d.Children = []*model.Department{}
		nodes[d.ID] = &d
	}
	roots := make([]*model.Department, 0)
	for _, d := range nodes {
		if d.ParentID == 0 {
			roots = append(roots, d)
			continue
		}
		if p, ok := nodes[d.ParentID]; ok {
			p.Children = append(p.Children, d)
		} else {
			roots = append(roots, d)
		}
	}
	var sortNodes func(children []*model.Department)
	sortNodes = func(children []*model.Department) {
		sort.Slice(children, func(i, j int) bool {
			if children[i].Sort == children[j].Sort {
				return children[i].ID < children[j].ID
			}
			return children[i].Sort < children[j].Sort
		})
		for _, c := range children {
			sortNodes(c.Children)
		}
	}
	sortNodes(roots)
	return roots
}

// DeptOptions 扁平化的部门下拉选项（带缩进）。
func (s *OrgService) DeptOptions() ([]dto.Option, error) {
	list, err := s.repos.Dept.ListEnabled()
	if err != nil {
		return nil, err
	}
	tree := buildTree(list)
	out := make([]dto.Option, 0, len(list))
	var walk func(nodes []*model.Department)
	walk = func(nodes []*model.Department) {
		for _, n := range nodes {
			label := n.Name
			if n.Level > 1 {
				label = strings.Repeat("　", n.Level-1) + "└ " + n.Name
			}
			out = append(out, dto.Option{Label: label, Value: fmt.Sprintf("%d", n.ID)})
			walk(n.Children)
		}
	}
	walk(tree)
	return out, nil
}

// CreateDept 新建部门，自动计算 path / level。
func (s *OrgService) CreateDept(req dto.DeptUpsertReq) (*model.Department, error) {
	d := &model.Department{
		ParentID: req.ParentID, Name: strings.TrimSpace(req.Name), Code: req.Code,
		EnterpriseCode: strings.TrimSpace(req.EnterpriseCode),
		Sort:           req.Sort, Status: req.Status, Remark: req.Remark,
		WeComDeptID: req.WeComDeptID, LeaderID: req.LeaderID,
	}
	if d.Status != model.StatusEnabled {
		d.Status = model.StatusEnabled
	}
	if req.ParentID > 0 {
		parent, err := s.repos.Dept.FindByID(req.ParentID)
		if err != nil {
			return nil, apperr.BadRequest("上级部门不存在")
		}
		d.Level = parent.Level + 1
	} else {
		d.Level = 1
	}
	if err := s.repos.Dept.Create(d); err != nil {
		return nil, err
	}
	// 回填 path
	path := "/" + strconv.FormatUint(d.ID, 10) + "/"
	if d.ParentID > 0 {
		parent, _ := s.repos.Dept.FindByID(d.ParentID)
		if parent != nil {
			path = parent.Path + strconv.FormatUint(d.ID, 10) + "/"
		}
	}
	d.Path = path
	if req.LeaderID > 0 {
		if leader, err := s.repos.Employee.FindByID(req.LeaderID); err == nil {
			d.LeaderName = leader.Name
		}
	}
	if err := s.repos.Dept.Save(d); err != nil {
		return nil, err
	}
	return d, nil
}

// UpdateDept 更新部门；父级变化时同步刷新子部门 path/level。
func (s *OrgService) UpdateDept(id uint64, req dto.DeptUpsertReq) (*model.Department, error) {
	d, err := s.repos.Dept.FindByID(id)
	if err != nil {
		return nil, apperr.NotFound("部门不存在")
	}
	if req.ParentID == id {
		return nil, apperr.BadRequest("上级部门不能是自己")
	}
	oldPath := d.Path
	moved := req.ParentID != d.ParentID

	newPath := "/" + strconv.FormatUint(d.ID, 10) + "/"
	level := 1
	if req.ParentID > 0 {
		parent, err := s.repos.Dept.FindByID(req.ParentID)
		if err != nil {
			return nil, apperr.BadRequest("上级部门不存在")
		}
		// oldPath 为空的历史数据无法做前缀判断，跳过该保护（否则任何移动都会被拒绝）
		if oldPath != "" && strings.HasPrefix(parent.Path, oldPath) {
			return nil, apperr.BadRequest("不能把部门移动到自己的下级部门")
		}
		newPath = parent.Path + strconv.FormatUint(d.ID, 10) + "/"
		level = parent.Level + 1
	}

	d.ParentID = req.ParentID
	d.Name = strings.TrimSpace(req.Name)
	d.Code = req.Code
	d.EnterpriseCode = strings.TrimSpace(req.EnterpriseCode)
	d.Sort = req.Sort
	d.Status = req.Status
	if d.Status != model.StatusDisabled {
		d.Status = model.StatusEnabled
	}
	d.Remark = req.Remark
	// 企微部门 ID 由通讯录同步维护：请求未携带时保留原值，
	// 否则前端部门表单（不提交该字段）每次保存都会把它清零，导致下次同步重复建部门。
	if req.WeComDeptID != 0 {
		d.WeComDeptID = req.WeComDeptID
	}
	// 负责人同理：未指定负责人时保留原值，避免普通编辑把导入/同步来的负责人清空。
	if req.LeaderID > 0 {
		d.LeaderID = req.LeaderID
		if leader, err := s.repos.Employee.FindByID(req.LeaderID); err == nil {
			d.LeaderName = leader.Name
		}
	}
	d.Path = newPath
	d.Level = level
	if err := s.repos.Dept.Save(d); err != nil {
		return nil, err
	}

	if moved && oldPath != "" && oldPath != newPath {
		children, err := s.repos.Dept.FindByPath(oldPath)
		if err == nil {
			for _, c := range children {
				if c.ID == d.ID {
					continue
				}
				c.Path = newPath + strings.TrimPrefix(c.Path, oldPath)
				c.Level = level + (strings.Count(strings.TrimPrefix(c.Path, newPath), "/"))
				if err := s.repos.Dept.Save(&c); err != nil {
					return nil, err
				}
			}
		}
		// 部门移动后同步刷新员工 / 提交记录上的部门路径快照，
		// 否则数据权限、导出过滤仍会拿旧 path 做前缀匹配而被排除。
		if err := s.refreshDeptSnapshotsByPath(oldPath, newPath); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// refreshDeptSnapshotsByPath 把 dept_path 以 oldPath 开头的员工与提交记录改为 newPath。
// 用 Go 侧按行重写而非 SQL 字符串函数拼接，兼容 SQLite / MySQL（两者 substr 语义不同）。
func (s *OrgService) refreshDeptSnapshotsByPath(oldPath, newPath string) error {
	if oldPath == "" || oldPath == newPath {
		return nil
	}
	// 员工
	var emps []struct {
		ID       uint64
		DeptPath string
	}
	if err := s.repos.Employee.DB().Model(&model.Employee{}).
		Select("id, dept_path").Where("dept_path LIKE ?", oldPath+"%").
		Scan(&emps).Error; err != nil {
		return err
	}
	for _, e := range emps {
		np := newPath + strings.TrimPrefix(e.DeptPath, oldPath)
		if err := s.repos.Employee.Updates(e.ID, map[string]interface{}{"dept_path": np}); err != nil {
			return err
		}
	}
	// 提交记录快照（保留历史名称列不动，快照语义）
	var subs []struct {
		ID       uint64
		DeptPath string
	}
	if err := s.repos.Submission.DB().Model(&model.FormSubmission{}).
		Select("id, dept_path").Where("dept_path LIKE ?", oldPath+"%").
		Scan(&subs).Error; err != nil {
		return err
	}
	for _, x := range subs {
		np := newPath + strings.TrimPrefix(x.DeptPath, oldPath)
		if err := s.repos.Submission.Updates(x.ID, map[string]interface{}{"dept_path": np}); err != nil {
			return err
		}
	}
	return nil
}

// DeleteDept 删除部门（存在下级或成员时禁止）。
func (s *OrgService) DeleteDept(id uint64) error {
	d, err := s.repos.Dept.FindByID(id)
	if err != nil {
		return apperr.NotFound("部门不存在")
	}
	hasChildren, err := s.repos.Dept.HasChildren(id)
	if err != nil {
		return err
	}
	if hasChildren {
		return apperr.Conflict("该部门下还有子部门，请先处理子部门")
	}
	count, err := s.repos.Dept.CountEmployees(id, false, d.Path)
	if err != nil {
		return err
	}
	if count > 0 {
		return apperr.Conflict("该部门下还有 %d 名成员，请先调整成员部门", count)
	}
	return s.repos.Dept.Delete(id)
}

// deptChain 返回从根到当前部门的链路。
func (s *OrgService) deptChain(deptID uint64) []model.Department {
	if deptID == 0 {
		return nil
	}
	d, err := s.repos.Dept.FindByID(deptID)
	if err != nil {
		return nil
	}
	ids := parsePathIDs(d.Path)
	if len(ids) == 0 {
		return []model.Department{*d}
	}
	list, err := s.repos.Dept.FindByIDs(ids)
	if err != nil {
		return []model.Department{*d}
	}
	byID := make(map[uint64]model.Department, len(list))
	for _, x := range list {
		byID[x.ID] = x
	}
	chain := make([]model.Department, 0, len(ids))
	for _, id := range ids {
		if x, ok := byID[id]; ok {
			chain = append(chain, x)
		}
	}
	if len(chain) == 0 {
		chain = append(chain, *d)
	}
	return chain
}

// SnapshotOf 生成部门层级快照。
func (s *OrgService) SnapshotOf(deptID uint64) DeptSnapshot {
	chain := s.deptChain(deptID)
	names := make([]string, 0, len(chain))
	snap := DeptSnapshot{DeptID: deptID}
	if len(chain) > 0 {
		snap.Path = chain[len(chain)-1].Path
		snap.Name = chain[len(chain)-1].Name
	}
	for _, c := range chain {
		names = append(names, c.Name)
	}
	snap.Names = names
	return snap
}

// ScopeDeptPath 返回管理员可见的数据范围（部门 path 前缀）；全局管理员返回空串。
func (s *OrgService) ScopeDeptPath(emp *model.Employee) string {
	if emp == nil {
		return ""
	}
	switch emp.Role {
	case model.RoleSuperAdmin, model.RoleAdmin:
		return ""
	case model.RoleManager:
		if emp.DeptPath != "" {
			return emp.DeptPath
		}
		if snap := s.SnapshotOf(emp.DeptID); snap.Path != "" {
			return snap.Path
		}
	}
	return ""
}

// ---------- 员工 ----------

func (s *OrgService) EmployeeList(q dto.EmployeeQuery) ([]model.Employee, int64, error) {
	q.Normalize()
	var ids []uint64
	for _, p := range strings.Split(q.IDs, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if v, err := strconv.ParseUint(p, 10, 64); err == nil && v > 0 {
			ids = append(ids, v)
		}
	}
	f := repository.EmployeeFilter{
		Keyword: q.Keyword, IDs: ids, DeptID: q.DeptID, DeptPath: q.DeptPath,
		Role: q.Role, Status: q.Status, Page: q.Page, PageSize: q.PageSize,
	}
	return s.repos.Employee.List(f)
}

func (s *OrgService) EmployeeDetail(id uint64) (*model.Employee, error) {
	e, err := s.repos.Employee.FindByID(id)
	if err != nil {
		return nil, apperr.NotFound("员工不存在")
	}
	return e, nil
}

func (s *OrgService) CreateEmployee(operator *model.Employee, req dto.EmployeeUpsertReq) (*model.Employee, error) {
	username := strings.TrimSpace(req.Username)
	if username == "" {
		return nil, apperr.BadRequest("登录账号不能为空")
	}
	if _, err := s.repos.Employee.FindByUsername(username); err == nil {
		return nil, apperr.Conflict("账号 %s 已存在", username)
	}
	role, err := s.validateRole(operator, req.Role)
	if err != nil {
		return nil, err
	}
	password := req.Password
	if password == "" {
		password = "123456"
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	e := &model.Employee{
		Username: username, PasswordHash: string(hash), Name: strings.TrimSpace(req.Name),
		EmployeeNo: req.EmployeeNo, Mobile: req.Mobile, Email: req.Email, Avatar: req.Avatar,
		Position: req.Position, Role: role, Status: model.StatusEnabled,
		DeptID: req.DeptID, EnterpriseCode: strings.TrimSpace(req.EnterpriseCode),
		PositionCode: model.NormalizePositionCode(req.PositionCode),
		PositionName: model.PositionNameOf(model.NormalizePositionCode(req.PositionCode)),
	}
	if req.Status != nil {
		e.Status = *req.Status
	}
	s.fillStoreSnapshot(e, req.StoreID, req.StoreCode)
	s.fillDeptSnapshot(e)
	if err := s.repos.Employee.Create(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *OrgService) UpdateEmployee(operator *model.Employee, id uint64, req dto.EmployeeUpsertReq) (*model.Employee, error) {
	e, err := s.repos.Employee.FindByID(id)
	if err != nil {
		return nil, apperr.NotFound("员工不存在")
	}
	if !CanManageEmployee(operator, e) {
		return nil, apperr.Forbidden("无权修改该账号")
	}
	// 目标当前是管理员时，只有超管可修改（防止管理员互相改密/停用/降级）
	if e.Role == model.RoleAdmin && !operator.IsSuperAdmin() {
		return nil, apperr.Forbidden("无权修改管理员账号")
	}
	// role 为空表示「不修改角色」：只有显式传值才校验并更新，避免只改姓名/部门时把管理员降级为普通员工
	role := ""
	if strings.TrimSpace(req.Role) != "" {
		r, err := s.validateRole(operator, req.Role)
		if err != nil {
			return nil, err
		}
		role = r
	}
	e.Name = strings.TrimSpace(req.Name)
	e.EmployeeNo = req.EmployeeNo
	e.Mobile = req.Mobile
	e.Email = req.Email
	e.Avatar = req.Avatar
	e.Position = req.Position
	e.DeptID = req.DeptID
	e.EnterpriseCode = strings.TrimSpace(req.EnterpriseCode)
	if pc := model.NormalizePositionCode(req.PositionCode); pc != "" || req.PositionCode == "" {
		e.PositionCode = pc
		e.PositionName = model.PositionNameOf(pc)
	}
	s.fillStoreSnapshot(e, req.StoreID, req.StoreCode)
	if role != "" {
		e.Role = role
	}
	if req.Status != nil {
		e.Status = *req.Status
	}
	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		e.PasswordHash = string(hash)
	}
	s.fillDeptSnapshot(e)
	if err := s.repos.Employee.Save(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (s *OrgService) DeleteEmployee(operator *model.Employee, id uint64) error {
	if operator.ID == id {
		return apperr.BadRequest("不能删除当前登录账号")
	}
	e, err := s.repos.Employee.FindByID(id)
	if err != nil {
		return apperr.NotFound("员工不存在")
	}
	if !CanManageEmployee(operator, e) {
		return apperr.Forbidden("无权停用该账号")
	}
	if e.Role == model.RoleAdmin && !operator.IsSuperAdmin() {
		return apperr.Forbidden("无权停用管理员账号")
	}
	return s.repos.Employee.Updates(id, map[string]interface{}{"status": model.StatusDisabled})
}

// CanManageEmployee 当前操作人能否管理目标账号（修改资料 / 重置密码 / 停用）。
// 规则：超管可管理所有人；管理员可管理非超管账号；部门管理员只能管理普通员工。
func CanManageEmployee(operator, target *model.Employee) bool {
	if operator == nil || target == nil {
		return false
	}
	if operator.IsSuperAdmin() {
		return true
	}
	if target.Role == model.RoleSuperAdmin {
		return false
	}
	switch operator.Role {
	case model.RoleAdmin:
		return true
	case model.RoleManager:
		return target.Role == model.RoleUser
	}
	return false
}

func (s *OrgService) ResetPassword(operator *model.Employee, id uint64, password string) error {
	e, err := s.repos.Employee.FindByID(id)
	if err != nil {
		return apperr.NotFound("员工不存在")
	}
	if !CanManageEmployee(operator, e) {
		return apperr.Forbidden("无权重置该账号的密码")
	}
	if password == "" {
		password = "123456"
	}
	if len(password) < 6 {
		return apperr.BadRequest("新密码至少 6 位")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.repos.Employee.Updates(id, map[string]interface{}{"password_hash": string(hash)})
}

func (s *OrgService) validateRole(operator *model.Employee, role string) (string, error) {
	role = strings.TrimSpace(role)
	if role == "" {
		return model.RoleUser, nil
	}
	switch role {
	case model.RoleUser:
		return role, nil
	case model.RoleManager, model.RoleAdmin:
		if operator.IsAdminLike() && operator.Role != model.RoleManager {
			return role, nil
		}
		return "", apperr.Forbidden("无权分配该角色")
	case model.RoleSuperAdmin:
		if operator.IsSuperAdmin() {
			return role, nil
		}
		return "", apperr.Forbidden("仅超级管理员可分配超级管理员角色")
	default:
		return "", apperr.BadRequest("未知角色: %s", role)
	}
}

func (s *OrgService) fillDeptSnapshot(e *model.Employee) {
	if e.DeptID == 0 {
		e.DeptName, e.DeptPath = "", ""
		return
	}
	snap := s.SnapshotOf(e.DeptID)
	e.DeptName = snap.Name
	e.DeptPath = snap.Path
	if len(snap.Names) > 0 {
		e.DeptName = snap.Names[len(snap.Names)-1]
	}
}

// fillStoreSnapshot 按门店 ID 或门店编码回填门店快照（门店人员关联）。
func (s *OrgService) fillStoreSnapshot(e *model.Employee, storeID uint64, storeCode string) {
	if storeID > 0 {
		if st, err := s.repos.Store.FindByID(storeID); err == nil {
			e.StoreID, e.StoreCode, e.StoreName = st.ID, st.Code, st.Name
			return
		}
	}
	if code := strings.TrimSpace(storeCode); code != "" {
		if st, err := s.repos.Store.FindByEnterpriseCode(e.EnterpriseCode, code); err == nil {
			e.StoreID, e.StoreCode, e.StoreName = st.ID, st.Code, st.Name
			return
		}
	}
	if storeID == 0 && storeCode == "" {
		e.StoreID, e.StoreCode, e.StoreName = 0, "", ""
	}
}

// ---------- 企业微信通讯录同步 ----------

// SyncResult 同步结果
type SyncResult struct {
	DeptCreated  int   `json:"deptCreated"`
	DeptUpdated  int   `json:"deptUpdated"`
	UserCreated  int   `json:"userCreated"`
	UserUpdated  int   `json:"userUpdated"`
	UserDisabled int   `json:"userDisabled"`
	DeptTotal    int   `json:"deptTotal"`
	UserTotal    int   `json:"userTotal"`
	FailedDepts  int   `json:"failedDepts"` // 成员列表拉取失败的部门数（这些部门不参与「停用已移除成员」）
	DurationMs   int64 `json:"durationMs"`
}

// SyncFromWeCom 同步部门与成员（同步调用，内部复用异步引擎；接口层请用 StartSyncFromWeCom）。
func (s *OrgService) SyncFromWeCom() (*SyncResult, error) {
	return s.syncFromWeCom(false, nil)
}

func (s *OrgService) findDeptByWeComID(id int64) *model.Department {
	list, err := s.repos.Dept.ListAll()
	if err != nil {
		return nil
	}
	for i := range list {
		if list[i].WeComDeptID == id {
			return &list[i]
		}
	}
	return nil
}

// upsertWeComUser 以企业微信成员身份落库（返回是否新建）。
func (s *OrgService) upsertWeComUser(u WeComUser, deptID uint64) (bool, error) {
	if u.UserID == "" {
		return false, nil
	}
	if exist, err := s.repos.Employee.FindByWeComUserID(u.UserID); err == nil {
		exist.Name = u.Name
		if u.Mobile != "" {
			exist.Mobile = u.Mobile
		}
		if u.Avatar != "" {
			exist.Avatar = u.Avatar
		}
		if u.Position != "" {
			exist.Position = u.Position
		}
		if deptID > 0 {
			exist.DeptID = deptID
			s.fillDeptSnapshot(exist)
		}
		return false, s.repos.Employee.Save(exist)
	}
	wecomID := u.UserID
	// 企业微信 UserID 即工号：先按工号匹配，再按用户名（wx_工号 / 工号）匹配，命中即绑定复用
	if exist, err := s.repos.Employee.FindByEmployeeNo(u.UserID); err == nil {
		return false, s.applyWeComUser(exist, u, wecomID, deptID)
	}
	for _, uname := range []string{"wx_" + u.UserID, u.UserID} {
		if exist, err := s.repos.Employee.FindByUsername(uname); err == nil {
			return false, s.applyWeComUser(exist, u, wecomID, deptID)
		}
	}
	e := &model.Employee{
		Username:    u.UserID,
		EmployeeNo:  u.UserID,
		Name:        u.Name,
		Mobile:      u.Mobile,
		Email:       u.Email,
		Avatar:      u.Avatar,
		Position:    u.Position,
		WeComUserID: &wecomID,
		Role:        model.RoleUser,
		Status:      model.StatusEnabled,
		DeptID:      deptID,
	}
	s.fillDeptSnapshot(e)
	if err := s.repos.Employee.Create(e); err != nil {
		// 并发同步兜底：再按企业微信 ID / 工号查一次，命中则视为已存在
		if _, ferr := s.repos.Employee.FindByWeComUserID(wecomID); ferr == nil {
			return false, nil
		}
		if _, ferr := s.repos.Employee.FindByEmployeeNo(wecomID); ferr == nil {
			return false, nil
		}
		return true, err
	}
	return true, nil
}

// applyWeComUser 把企业微信身份绑定到已有员工并同步字段。
func (s *OrgService) applyWeComUser(exist *model.Employee, u WeComUser, wecomID string, deptID uint64) error {
	_ = s.repos.Employee.Updates(exist.ID, map[string]interface{}{"wecom_user_id": wecomID})
	exist.WeComUserID = &wecomID
	if strings.TrimSpace(exist.EmployeeNo) == "" {
		exist.EmployeeNo = wecomID
	}
	if u.Name != "" {
		exist.Name = u.Name
	}
	if u.Mobile != "" {
		exist.Mobile = u.Mobile
	}
	if u.Avatar != "" {
		exist.Avatar = u.Avatar
	}
	if u.Position != "" {
		exist.Position = u.Position
	}
	if deptID > 0 {
		exist.DeptID = deptID
		s.fillDeptSnapshot(exist)
	}
	return s.repos.Employee.Save(exist)
}

func parsePathIDs(path string) []uint64 {
	parts := strings.Split(strings.Trim(path, "/"), "/")
	ids := make([]uint64, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			continue
		}
		if id, err := strconv.ParseUint(p, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	return ids
}

// HashPassword 生成 bcrypt 密码哈希（种子数据/内部使用）。
func HashPassword(pwd string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
	return string(b), err
}

// CheckPassword 校验密码。
func CheckPassword(hash, pwd string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pwd)) == nil
}
