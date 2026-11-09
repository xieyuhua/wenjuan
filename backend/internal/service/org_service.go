package service

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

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
		if strings.HasPrefix(parent.Path, oldPath) {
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
	d.Remark = req.Remark
	d.WeComDeptID = req.WeComDeptID
	d.LeaderID = req.LeaderID
	d.LeaderName = ""
	if req.LeaderID > 0 {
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
	}
	return d, nil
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
	f := repository.EmployeeFilter{
		Keyword: q.Keyword, DeptID: q.DeptID, DeptPath: q.DeptPath,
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
	if e.IsSuperAdmin() && !operator.IsSuperAdmin() {
		return nil, apperr.Forbidden("无权修改超级管理员账号")
	}
	role, err := s.validateRole(operator, req.Role)
	if err != nil {
		return nil, err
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
	if e.IsSuperAdmin() && !operator.IsSuperAdmin() {
		return apperr.Forbidden("无权删除超级管理员账号")
	}
	return s.repos.Employee.Updates(id, map[string]interface{}{"status": model.StatusDisabled})
}

func (s *OrgService) ResetPassword(id uint64, password string) error {
	if password == "" {
		password = "123456"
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
	DeptCreated int `json:"deptCreated"`
	DeptUpdated int `json:"deptUpdated"`
	UserCreated int `json:"userCreated"`
	UserUpdated int `json:"userUpdated"`
}

// SyncFromWeCom 从企业微信同步部门与成员。
func (s *OrgService) SyncFromWeCom() (*SyncResult, error) {
	if s.wecom == nil || !s.wecom.Enabled() {
		return nil, apperr.BadRequest("未配置企业微信，无法同步通讯录")
	}
	res := &SyncResult{}
	depts, err := s.wecom.GetDeptList()
	if err != nil {
		return nil, apperr.Internal("获取企业微信部门失败: %v", err)
	}
	// 按层级深度排序，保证父级先落库
	sort.Slice(depts, func(i, j int) bool { return depts[i].ParentID < depts[j].ParentID })

	wecomToLocal := make(map[int64]uint64, len(depts))
	for _, wd := range depts {
		exist := s.findDeptByWeComID(wd.ID)
		if exist != nil {
			exist.Name = wd.Name
			if wd.ParentID > 0 {
				if pid, ok := wecomToLocal[wd.ParentID]; ok && pid != exist.ParentID {
					exist.ParentID = pid
				}
			}
			if err := s.repos.Dept.Save(exist); err != nil {
				return nil, err
			}
			wecomToLocal[wd.ID] = exist.ID
			res.DeptUpdated++
			continue
		}
		parentID := uint64(0)
		if pid, ok := wecomToLocal[wd.ParentID]; ok {
			parentID = pid
		}
		d, err := s.CreateDept(dto.DeptUpsertReq{
			ParentID: parentID, Name: wd.Name, Status: model.StatusEnabled, WeComDeptID: wd.ID,
		})
		if err != nil {
			return nil, err
		}
		wecomToLocal[wd.ID] = d.ID
		res.DeptCreated++
	}

	for _, wd := range depts {
		users, err := s.wecom.GetDeptUsers(wd.ID)
		if err != nil {
			continue
		}
		localDeptID := wecomToLocal[wd.ID]
		for _, u := range users {
			created, err := s.upsertWeComUser(u, localDeptID)
			if err != nil {
				continue
			}
			if created {
				res.UserCreated++
			} else {
				res.UserUpdated++
			}
		}
	}
	return res, nil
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
