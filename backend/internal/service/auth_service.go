package service

import (
	"fmt"
	"strings"
	"time"

	"formcenter/internal/config"
	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/jwtutil"
	"formcenter/internal/repository"
)

// AuthService 登录鉴权：账号密码 / 企业微信授权 / Mock 登录
type AuthService struct {
	repos   *repository.Repos
	cfg     *config.Config
	jwt     *jwtutil.Manager
	setting *SettingService
	wecom   WeComClient
	org     *OrgService
}

func NewAuthService(repos *repository.Repos, cfg *config.Config, jwtMgr *jwtutil.Manager,
	setting *SettingService, wecom WeComClient, org *OrgService) *AuthService {
	return &AuthService{repos: repos, cfg: cfg, jwt: jwtMgr, setting: setting, wecom: wecom, org: org}
}

// LoginWithPassword 账号密码登录。
func (s *AuthService) LoginWithPassword(username, password string) (*dto.LoginResp, error) {
	if !s.setting.Bool(SwitchPasswordLogin, true) {
		return nil, apperr.Forbidden("账号密码登录已关闭，请使用企业微信登录")
	}
	username = strings.TrimSpace(username)
	// 支持「账号 / 工号」两种登录名：先按用户名精确匹配，未命中再按工号匹配
	e, err := s.repos.Employee.FindByUsername(username)
	if err != nil {
		if byNo, nerr := s.repos.Employee.FindByEmployeeNo(username); nerr == nil {
			e, err = byNo, nil
		}
	}
	if err != nil {
		return nil, apperr.BadRequest("账号或密码错误")
	}
	if e.Status != model.StatusEnabled {
		return nil, apperr.Forbidden("账号已被停用，请联系管理员")
	}
	if !CheckPassword(e.PasswordHash, password) {
		return nil, apperr.BadRequest("账号或密码错误")
	}
	return s.issueToken(e)
}

// WeComAuthorizeURL 返回企业微信授权地址（含 mock 标记）。
func (s *AuthService) WeComAuthorizeURL(state, redirectURI string) (url string, mock bool, err error) {
	if !s.setting.Bool(SwitchWeComLogin, true) {
		return "", false, apperr.Forbidden("企业微信登录已关闭")
	}
	if s.wecom == nil || !s.wecom.Enabled() {
		return "", false, apperr.BadRequest("企业微信登录未配置")
	}
	return s.wecom.AuthorizeURL(state, redirectURI), s.wecom.Mock(), nil
}

// LoginByWeComCode 企业微信回调：用 code 换取成员身份并登录。
func (s *AuthService) LoginByWeComCode(code string) (*dto.LoginResp, error) {
	userID, err := s.wecom.GetUserIDByCode(code)
	if err != nil {
		return nil, apperr.BadRequest("%s", err.Error())
	}
	u, err := s.wecom.GetUser(userID)
	if err != nil {
		return nil, apperr.BadRequest("%s", err.Error())
	}
	e, err := s.upsertWeComEmployee(u)
	if err != nil {
		return nil, err
	}
	if e.Status != model.StatusEnabled {
		return nil, apperr.Forbidden("账号已被停用，请联系管理员")
	}
	return s.issueToken(e)
}

// MockLogin 本地开发用：直接以指定企业微信 userId 登录。
func (s *AuthService) MockLogin(userID, name string) (*dto.LoginResp, error) {
	if !s.cfg.MockLoginEnabled() {
		return nil, apperr.Forbidden("当前环境未开启模拟登录")
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return nil, apperr.BadRequest("请选择模拟登录账号")
	}
	u, err := s.wecom.GetUser(userID)
	if err != nil || u == nil {
		u = &WeComUser{UserID: userID, Name: userID}
	}
	if name != "" {
		u.Name = name
	}
	e, err := s.upsertWeComEmployee(u)
	if err != nil {
		return nil, err
	}
	return s.issueToken(e)
}

// upsertWeComEmployee 企业微信身份 → 本地员工。
func (s *AuthService) upsertWeComEmployee(u *WeComUser) (*model.Employee, error) {
	if u == nil || strings.TrimSpace(u.UserID) == "" {
		return nil, apperr.BadRequest("未获取到企业微信成员身份")
	}
	if e, err := s.repos.Employee.FindByWeComUserID(u.UserID); err == nil {
		updates := map[string]interface{}{}
		if u.Name != "" && u.Name != e.Name {
			updates["name"] = u.Name
			e.Name = u.Name
		}
		if u.Mobile != "" && u.Mobile != e.Mobile {
			updates["mobile"] = u.Mobile
			e.Mobile = u.Mobile
		}
		if u.Avatar != "" {
			updates["avatar"] = u.Avatar
			e.Avatar = u.Avatar
		}
		if len(updates) > 0 {
			_ = s.repos.Employee.Updates(e.ID, updates)
		}
		return e, nil
	}

	// 企业微信的 UserID 即工号：先按工号匹配，再按用户名（userId / wx_userId 两种写法）、手机号兜底
	if e := s.findByEmployeeNo(u.UserID); e != nil {
		return s.bindWeCom(e, u), nil
	}
	for _, uname := range []string{u.UserID, "wx_" + u.UserID} {
		if e, err := s.repos.Employee.FindByUsername(uname); err == nil {
			return s.bindWeCom(e, u), nil
		}
	}
	if u.Mobile != "" {
		if list, _, err := s.repos.Employee.List(repository.EmployeeFilter{
			Keyword: u.Mobile, Page: 1, PageSize: 1,
		}); err == nil && len(list) > 0 {
			return s.bindWeCom(&list[0], u), nil
		}
	}

	// 自动开户：UserID 即工号，用户名与工号都用它
	deptID := uint64(0)
	if len(u.DeptIDs) > 0 {
		if depts, err := s.repos.Dept.FindByWeComIDs([]int64{u.DeptIDs[0]}); err == nil && len(depts) > 0 {
			deptID = depts[0].ID
		}
	}
	wecomID := u.UserID
	e := &model.Employee{
		Username:    s.uniqueUsername(u.UserID, "wx_"+u.UserID),
		EmployeeNo:  u.UserID,
		Name:        firstNonEmpty(u.Name, u.UserID),
		Mobile:      u.Mobile,
		Email:       u.Email,
		Avatar:      u.Avatar,
		Position:    u.Position,
		WeComUserID: &wecomID,
		DeptID:      deptID,
		Role:        model.RoleUser,
		Status:      model.StatusEnabled,
	}
	if e.Name == "" {
		e.Name = u.UserID
	}
	if deptID > 0 {
		if snap := s.org.SnapshotOf(deptID); snap.Path != "" {
			e.DeptName = snap.Name
			e.DeptPath = snap.Path
		}
	}
	if err := s.repos.Employee.Create(e); err != nil {
		// 并发首次登录 / 编码冲突兜底：再查一次并复用已有账号，避免用户看到 1062
		if reused := s.reuseExistingWeComUser(u, wecomID); reused != nil {
			return reused, nil
		}
		return nil, apperr.Internal("创建本地账号失败（工号 %s 可能已被占用）：%v", e.Username, err)
	}
	return e, nil
}

// uniqueUsername 依次尝试候选登录名（工号优先，其次 wx_工号），返回第一个没被占用的；
// 都被占用时追加 _2、_3 …
func (s *AuthService) uniqueUsername(candidates ...string) string {
	for _, base := range candidates {
		base = strings.TrimSpace(base)
		if base == "" {
			continue
		}
		if _, err := s.repos.Employee.FindByUsername(base); err != nil {
			return base
		}
		for i := 2; i <= 50; i++ {
			cand := fmt.Sprintf("%s_%d", base, i)
			if _, err := s.repos.Employee.FindByUsername(cand); err != nil {
				return cand
			}
		}
	}
	return fmt.Sprintf("wx_%d", time.Now().UnixNano())
}

// findByEmployeeNo 按工号找员工（企业微信 UserID 即工号）。
func (s *AuthService) findByEmployeeNo(no string) *model.Employee {
	no = strings.TrimSpace(no)
	if no == "" {
		return nil
	}
	if e, err := s.repos.Employee.FindByEmployeeNo(no); err == nil {
		return e
	}
	return nil
}

// bindWeCom 把企业微信身份绑定到已有员工上（顺带补齐工号、姓名、手机号、头像）。
func (s *AuthService) bindWeCom(e *model.Employee, u *WeComUser) *model.Employee {
	wecomID := u.UserID
	updates := map[string]interface{}{"wecom_user_id": wecomID}
	if strings.TrimSpace(e.EmployeeNo) == "" {
		updates["employee_no"] = u.UserID
		e.EmployeeNo = u.UserID
	}
	if u.Mobile != "" && e.Mobile == "" {
		updates["mobile"] = u.Mobile
		e.Mobile = u.Mobile
	}
	if u.Name != "" && e.Name == "" {
		updates["name"] = u.Name
		e.Name = u.Name
	}
	if u.Avatar != "" && e.Avatar == "" {
		updates["avatar"] = u.Avatar
		e.Avatar = u.Avatar
	}
	_ = s.repos.Employee.Updates(e.ID, updates)
	e.WeComUserID = &wecomID
	return e
}

// reuseExistingWeComUser 创建失败后按企业微信 ID / 工号 / 用户名再找一次，命中则直接复用。
func (s *AuthService) reuseExistingWeComUser(u *WeComUser, wecomID string) *model.Employee {
	if e, err := s.repos.Employee.FindByWeComUserID(wecomID); err == nil {
		return e
	}
	if e := s.findByEmployeeNo(wecomID); e != nil {
		return s.bindWeCom(e, u)
	}
	for _, uname := range []string{u.UserID, "wx_" + u.UserID} {
		if e, err := s.repos.Employee.FindByUsername(uname); err == nil {
			return s.bindWeCom(e, u)
		}
	}
	return nil
}

func (s *AuthService) issueToken(e *model.Employee) (*dto.LoginResp, error) {
	token, exp, err := s.jwt.Generate(e.ID, e.Role)
	if err != nil {
		return nil, apperr.Internal("签发登录凭证失败")
	}
	now := time.Now()
	_ = s.repos.Employee.Updates(e.ID, map[string]interface{}{"last_login_at": now})
	return &dto.LoginResp{
		Token:     token,
		ExpiresAt: exp.Format(time.DateTime),
		Profile:   s.BuildProfile(e),
	}, nil
}

// BuildProfile 生成前端所需的个人资料。
func (s *AuthService) BuildProfile(e *model.Employee) *dto.ProfileVO {
	if e == nil {
		return nil
	}
	snap := s.org.SnapshotOf(e.DeptID)
	names := snap.Names
	p := &dto.ProfileVO{
		ID:           e.ID,
		Username:     e.Username,
		Name:         e.Name,
		Avatar:       e.Avatar,
		Mobile:       e.Mobile,
		EmployeeNo:   e.EmployeeNo,
		Position:     e.Position,
		Role:         e.Role,
		RoleName:     roleName(e.Role),
		DeptID:       e.DeptID,
		DeptName:     e.DeptName,
		DeptPath:     e.DeptPath,
		DeptNames:    names,
		DeptFullName: strings.Join(names, " / "),
		IsAdmin:      e.IsAdminLike(),
		IsSuperAdmin: e.IsSuperAdmin(),
	}
	if p.DeptName == "" && len(names) > 0 {
		p.DeptName = names[len(names)-1]
	}
	return p
}

// Me 获取当前登录人信息。
func (s *AuthService) Me(employeeID uint64) (*dto.ProfileVO, error) {
	e, err := s.repos.Employee.FindByID(employeeID)
	if err != nil {
		return nil, apperr.Unauthorized("登录已失效，请重新登录")
	}
	if e.Status != model.StatusEnabled {
		return nil, apperr.Forbidden("账号已被停用")
	}
	return s.BuildProfile(e), nil
}

// ChangePassword 修改密码。
func (s *AuthService) ChangePassword(employeeID uint64, oldPwd, newPwd string) error {
	e, err := s.repos.Employee.FindByID(employeeID)
	if err != nil {
		return apperr.NotFound("账号不存在")
	}
	if !CheckPassword(e.PasswordHash, oldPwd) {
		return apperr.BadRequest("原密码不正确")
	}
	if len(newPwd) < 6 {
		return apperr.BadRequest("新密码至少 6 位")
	}
	return s.ResetPasswordByID(e.ID, newPwd)
}

// ResetPasswordByID 直接重设密码（管理员重置/用户改密复用）。
func (s *AuthService) ResetPasswordByID(employeeID uint64, newPwd string) error {
	hash, err := HashPassword(newPwd)
	if err != nil {
		return err
	}
	return s.repos.Employee.Updates(employeeID, map[string]interface{}{"password_hash": hash})
}

func roleName(role string) string {
	switch role {
	case model.RoleSuperAdmin:
		return "超级管理员"
	case model.RoleAdmin:
		return "管理员"
	case model.RoleManager:
		return "部门管理员"
	default:
		return "普通员工"
	}
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

// ErrWeComNotConfigured 便于 handler 判断。
var ErrWeComNotConfigured = fmt.Errorf("企业微信未配置")
