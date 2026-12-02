package service

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/formfield"
	"formcenter/internal/repository"
)

// SubmissionService 提交记录、核销、统计
type SubmissionService struct {
	repos   *repository.Repos
	setting *SettingService
	org     *OrgService
	formSvc *FormService
}

func NewSubmissionService(repos *repository.Repos, setting *SettingService, org *OrgService, formSvc *FormService) *SubmissionService {
	return &SubmissionService{repos: repos, setting: setting, org: org, formSvc: formSvc}
}

// Create 提交表单（核心链路：权限 → 规则 → 字段校验 → 门店解析 → 组织快照 → 落库）
func (s *SubmissionService) Create(emp *model.Employee, req dto.SubmissionCreateReq, ip string) (*model.FormSubmission, error) {
	if !s.setting.Bool(SwitchFormCenter, true) {
		return nil, apperr.Forbidden("表单中心已关闭")
	}
	form, err := s.repos.Form.FindByID(req.FormID)
	if err != nil {
		return nil, apperr.NotFound("表单不存在")
	}
	if !s.formSvc.visibleTo(form, emp) {
		return nil, apperr.Forbidden("无权提交该表单")
	}
	if !form.IsOpen() {
		return nil, apperr.Conflict("表单未开放提交")
	}
	if form.AdminOnly && !emp.IsAdminLike() {
		return nil, apperr.Forbidden("该表单仅管理员可提交")
	}

	// 提交次数限制
	counts, err := s.repos.Submission.CountByForm(emp.ID)
	if err != nil {
		return nil, err
	}
	myCount := counts[form.ID]
	if !form.AllowMultiple && myCount > 0 {
		return nil, apperr.Conflict("该表单每人限提交一次，你已提交过")
	}
	if form.MaxSubmitPerUser > 0 && myCount >= int64(form.MaxSubmitPerUser) {
		return nil, apperr.Conflict("每人最多提交 %d 次，已达上限", form.MaxSubmitPerUser)
	}

	// 字段校验
	fields, err := form.ParseFields()
	if err != nil {
		return nil, apperr.Internal("表单字段定义异常")
	}
	if len(fields) == 0 {
		return nil, apperr.BadRequest("该表单尚未配置字段")
	}
	normalized, err := formfield.Validate(fields, req.Data)
	if err != nil {
		return nil, apperr.BadRequest("%s", err.Error())
	}

	// 门店字段解析
	var storeID uint64
	var storeName string
	for _, f := range fields {
		if f.Type != formfield.TypeStore {
			continue
		}
		raw, _ := normalized[f.Key].(string)
		if strings.TrimSpace(raw) == "" {
			continue
		}
		st, err := s.resolveStore(raw, req.StoreID)
		if err != nil {
			return nil, err
		}
		normalized[f.Key] = st.Name
		if storeID == 0 {
			storeID, storeName = st.ID, st.Name
		}
	}
	if storeID == 0 && req.StoreID > 0 {
		if st, err := s.repos.Store.FindByID(req.StoreID); err == nil {
			storeID, storeName = st.ID, st.Name
		}
	}
	if form.RequireStore && storeID == 0 {
		return nil, apperr.BadRequest("请选择门店")
	}

	dataJSON, err := model.EncodeJSON(normalized)
	if err != nil {
		return nil, err
	}

	// 组织层级快照（导出必带）
	snap := s.org.SnapshotOf(emp.DeptID)
	levels := padLevels(snap.Names, 5)
	verifyStatus := model.VerifyStatusNone
	verifyCode := ""
	if form.NeedVerify {
		verifyStatus = model.VerifyStatusPending
		verifyCode = genVerifyCode()
	}
	source := req.Source
	if source != "wecom" {
		source = "web"
	}

	sub := &model.FormSubmission{
		FormID: form.ID, FormTitle: form.Title, FormType: form.Type,
		EmployeeID: emp.ID, EmployeeName: emp.Name, EmployeeNo: emp.EmployeeNo, Mobile: emp.Mobile,
		DeptID: emp.DeptID, DeptPath: snap.Path, DeptNames: strings.Join(snap.Names, "/"),
		DeptLevel: len(snap.Names),
		DeptL1:    levels[0], DeptL2: levels[1], DeptL3: levels[2], DeptL4: levels[3], DeptL5: levels[4],
		StoreID: storeID, StoreName: storeName,
		Data:         dataJSON,
		Status:       model.SubmissionStatusSubmitted,
		VerifyStatus: verifyStatus,
		VerifyCode:   verifyCode,
		SubmitIP:     ip,
		Source:       source,
		Remark:       req.Remark,
	}
	if err := s.repos.Submission.Create(sub); err != nil {
		return nil, err
	}
	return sub, nil
}

func (s *SubmissionService) resolveStore(raw string, fallbackID uint64) (*model.Store, error) {
	v := strings.TrimSpace(raw)
	if v == "" && fallbackID > 0 {
		st, err := s.repos.Store.FindByID(fallbackID)
		if err != nil {
			return nil, apperr.BadRequest("门店不存在")
		}
		return st, nil
	}
	// 纯数字视为门店 ID
	if id, err := parseUint(v); err == nil && id > 0 {
		if st, err := s.repos.Store.FindByID(id); err == nil {
			return st, nil
		}
	}
	if st, err := s.repos.Store.FindByName(v); err == nil {
		return st, nil
	}
	if fallbackID > 0 {
		if st, err := s.repos.Store.FindByID(fallbackID); err == nil {
			return st, nil
		}
	}
	return nil, apperr.BadRequest("门店「%s」不存在或已停用", v)
}

// List 记录列表。mine=true 表示「我的提交」。
func (s *SubmissionService) List(emp *model.Employee, q dto.SubmissionQuery) ([]model.FormSubmission, int64, error) {
	q.Normalize()
	f := repository.SubmissionFilter{
		FormID: q.FormID, FormType: q.FormType, StoreID: q.StoreID,
		Status: q.Status, VerifyStatus: q.VerifyStatus, Keyword: q.Keyword,
		Page: q.Page, PageSize: q.PageSize,
	}
	// 「待核销」里不该出现已作废记录（作废后 verify_status 仍是 pending）
	if q.Status == "" && strings.EqualFold(q.VerifyStatus, model.VerifyStatusPending) {
		f.ExcludeCanceled = true
	}
	start, err := parseDayStart(q.StartDate)
	if err != nil {
		return nil, 0, apperr.BadRequest("开始日期格式不正确")
	}
	end, err := parseDayEnd(q.EndDate)
	if err != nil {
		return nil, 0, apperr.BadRequest("结束日期格式不正确")
	}
	f.StartTime, f.EndTime = start, end

	if q.Mine {
		if !s.setting.Bool(SwitchSelfView, true) {
			return nil, 0, apperr.Forbidden("查看提交记录功能已关闭")
		}
		f.EmployeeID = emp.ID
		// 与详情页 canView 保持一致：表单关闭了「员工可查看本人记录」时，列表也不应显示该表单记录
		if ids, err := s.selfViewFormIDs(); err == nil && ids != nil {
			f.FormIDs = ids
		}
	} else {
		if !emp.IsAdminLike() {
			return nil, 0, apperr.Forbidden("无权查看全部记录")
		}
		if scope := s.org.ScopeDeptPath(emp); scope != "" {
			f.DeptPath = scope
		}
		if q.EmployeeID > 0 {
			f.EmployeeID = q.EmployeeID
		}
		if q.DeptID > 0 {
			f.DeptID = q.DeptID
		}
	}
	list, total, err := s.repos.Submission.List(f, 0)
	if list == nil {
		list = []model.FormSubmission{}
	}
	// 「我的记录」补上逐条可否核销（本人核销模式在员工端直接出按钮）
	if q.Mine && err == nil {
		for i := range list {
			s.enrichVerify(emp, &list[i])
		}
	}
	return list, total, err
}

// Detail 记录详情（带权限校验）。
func (s *SubmissionService) Detail(emp *model.Employee, id uint64) (*model.FormSubmission, error) {
	sub, err := s.repos.Submission.FindByID(id)
	if err != nil {
		return nil, apperr.NotFound("记录不存在")
	}
	if !s.canView(sub, emp) {
		return nil, apperr.Forbidden("无权查看该记录")
	}
	s.enrichVerify(emp, sub)
	return sub, nil
}

func (s *SubmissionService) canView(sub *model.FormSubmission, emp *model.Employee) bool {
	if emp == nil {
		return false
	}
	if sub.EmployeeID == emp.ID {
		if !s.setting.Bool(SwitchSelfView, true) {
			return false
		}
		if form, err := s.repos.Form.FindByID(sub.FormID); err == nil && !form.AllowSelfView {
			return false
		}
		return true
	}
	// 同部门同事：核销类表单允许「本人 + 同事」及以上档位核销时可见（便于代核销）
	if sub.FormType == model.FormTypeVerify {
		if form, err := s.repos.Form.FindByID(sub.FormID); err == nil {
			if verifyModeRank(s.EffectiveVerifyMode(form)) >= verifyModeRank(model.VerifyModePeer) && sameDeptPath(emp.DeptPath, sub.DeptPath) {
				return true
			}
		}
	}
	if !emp.IsAdminLike() {
		return false
	}
	if scope := s.org.ScopeDeptPath(emp); scope != "" {
		return strings.HasPrefix(sub.DeptPath, scope)
	}
	return true
}

// Verify 核销通过（统一入口：后台管理员、提交人本人、同部门同事，权限由核销模式决定）。
func (s *SubmissionService) Verify(emp *model.Employee, id uint64, remark string) (*model.FormSubmission, error) {
	sub, err := s.repos.Submission.FindByID(id)
	if err != nil {
		return nil, apperr.NotFound("记录不存在")
	}
	if ok, reason := s.CanVerify(emp, sub); !ok {
		return nil, apperr.Forbidden("%s", reason)
	}
	now := time.Now()
	updates := map[string]interface{}{
		"status":         model.SubmissionStatusVerified,
		"verify_status":  model.VerifyStatusPassed,
		"verify_by_id":   emp.ID,
		"verify_by_name": emp.Name,
		"verify_at":      now,
		"verify_remark":  remark,
		"verify_times":   sub.VerifyTimes + 1,
	}
	if err := s.repos.Submission.Updates(id, updates); err != nil {
		return nil, err
	}
	return s.repos.Submission.FindByID(id)
}

// ---------- 核销权限：角色档（系统设置）+ 表单档 双重开关 ----------

// EffectiveVerifyMode 生效的核销模式：角色档与表单档同时生效，取更严格的一档。
// verifyModeRank 越大越宽松：admin（仅后台）< self（本人）< peer（本人+同部门）< dept（本部门及下级）< all（全部可见范围）。
func verifyModeRank(mode string) int {
	switch mode {
	case model.VerifyModeAll:
		return 5
	case model.VerifyModeDept:
		return 4
	case model.VerifyModePeer:
		return 3
	case model.VerifyModeSelf:
		return 2
	default:
		return 1
	}
}

func (s *SubmissionService) EffectiveVerifyMode(form *model.Form) string {
	global := s.setting.VerifyMode()
	if form == nil || form.VerifyMode == model.VerifyModeFollow || !model.IsValidVerifyMode(form.VerifyMode) {
		return global
	}
	// 双重开关：角色档（系统设置）与表单档同时生效，取更严格的一档——两者都允许才可以核销
	if verifyModeRank(form.VerifyMode) < verifyModeRank(global) {
		return form.VerifyMode
	}
	return global
}

// CanVerify 判定当前用户能否核销该记录，第二返回值为不可核销原因。
// 三重判断：① 核销档位（角色档 + 表单档取更严格者）② 可核销他人的角色名单 ③ 查看数据权限范围。
func (s *SubmissionService) CanVerify(emp *model.Employee, sub *model.FormSubmission) (bool, string) {
	if emp == nil || sub == nil {
		return false, "未登录"
	}
	if !s.setting.Bool(SwitchVerify, true) {
		return false, "核销功能已关闭"
	}
	if sub.FormType != model.FormTypeVerify {
		return false, "该记录所属表单不是核销类表单"
	}
	switch sub.VerifyStatus {
	case model.VerifyStatusPassed:
		return false, "该记录已核销"
	case model.VerifyStatusRejected:
		return false, "该记录已驳回"
	}
	if sub.Status == model.SubmissionStatusCanceled {
		return false, "该记录已作废"
	}
	mode := s.setting.VerifyMode()
	if form, err := s.repos.Form.FindByID(sub.FormID); err == nil {
		mode = s.EffectiveVerifyMode(form)
	}

	// ③ 查看数据权限：核销不能超出本人可见的数据范围（超管/管理员为全公司，部门管理员为本部门及下级）
	scope := s.org.ScopeDeptPath(emp)
	inScope := scope == "" || strings.HasPrefix(strings.TrimSpace(sub.DeptPath), scope)

	// ① 提交人本人：只要档位不是「仅后台」且记录在可见范围内即可核销
	if sub.EmployeeID == emp.ID {
		if mode == model.VerifyModeAdmin && !emp.IsAdminLike() {
			return false, "该表单仅后台可核销"
		}
		return true, ""
	}

	// 以下是「他人提交的记录」
	if !inScope {
		return false, "超出你可查看的数据范围，不能核销"
	}
	// ② 角色维度：后台账号（超管/管理员/部门管理员）在数据范围内始终可核销全部可见记录
	if emp.IsAdminLike() {
		return true, ""
	}
	switch mode {
	case model.VerifyModeAdmin:
		return false, "该表单仅后台可核销"
	case model.VerifyModeSelf:
		return false, "该表单仅提交人本人可核销"
	case model.VerifyModePeer:
		if !sameDeptPath(emp.DeptPath, sub.DeptPath) {
			return false, "仅同部门同事可代为核销"
		}
		return true, ""
	default: // dept / all：只有名单内角色能扩大核销范围
		if !s.setting.RoleCanVerifyOthers(emp.Role) {
			return false, "当前角色不在可核销他人记录的角色名单内"
		}
		if !sameDeptPath(emp.DeptPath, sub.DeptPath) {
			return false, "仅本部门及下级人员可核销"
		}
		return true, ""
	}
}

// enrichVerify 给记录补上「当前登录人能否核销」的运行时信息。
func (s *SubmissionService) enrichVerify(emp *model.Employee, sub *model.FormSubmission) {
	sub.EffectiveMode = s.setting.VerifyMode()
	if form, err := s.repos.Form.FindByID(sub.FormID); err == nil {
		sub.EffectiveMode = s.EffectiveVerifyMode(form)
	}
	ok, reason := s.CanVerify(emp, sub)
	sub.CanVerify = ok
	sub.VerifyDeniedReason = reason
}

// sameDeptPath 部门路径互为前缀（含上下级）即视为同部门；路径以 / 结尾避免 /1/3 误配 /1/30。
func sameDeptPath(a, b string) bool {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == "" || b == "" {
		return false
	}
	if !strings.HasSuffix(a, "/") {
		a += "/"
	}
	if !strings.HasSuffix(b, "/") {
		b += "/"
	}
	return strings.HasPrefix(b, a) || strings.HasPrefix(a, b)
}

// VerifyForms 核销台可用表单列表（核销类 + 当前用户可见），附待核销数。
func (s *SubmissionService) VerifyForms(emp *model.Employee) ([]dto.VerifyFormOption, error) {
	forms, err := s.repos.Form.ListEnabled()
	if err != nil {
		return nil, err
	}
	pendingByForm, _ := s.repos.Submission.CountPendingByForm()
	out := make([]dto.VerifyFormOption, 0, len(forms))
	for i := range forms {
		f := &forms[i]
		if f.Type != model.FormTypeVerify {
			continue
		}
		if !emp.IsAdminLike() && !s.formSvc.visibleTo(f, emp) {
			continue
		}
		out = append(out, dto.VerifyFormOption{
			ID:         f.ID,
			Title:      f.Title,
			VerifyMode: s.EffectiveVerifyMode(f),
			Pending:    pendingByForm[f.ID],
		})
	}
	return out, nil
}

// VerifyDesk 核销台查询：按表单筛选 + 关键字（核销码/姓名/手机号/门店）检索，附是否可核销。
func (s *SubmissionService) VerifyDesk(emp *model.Employee, q dto.VerifyDeskQuery) ([]model.FormSubmission, int64, error) {
	if !s.setting.Bool(SwitchVerify, true) {
		return nil, 0, apperr.Forbidden("核销功能已关闭")
	}
	q.Normalize()
	f := repository.SubmissionFilter{
		FormID:       q.FormID,
		FormType:     model.FormTypeVerify,
		StoreID:      q.StoreID,
		VerifyStatus: strings.TrimSpace(q.VerifyStatus),
		Keyword:      strings.TrimSpace(q.Keyword),
		Page:         q.Page,
		PageSize:     q.PageSize,
	}
	showAll := strings.EqualFold(f.VerifyStatus, "all")
	if f.VerifyStatus == "" {
		f.VerifyStatus = model.VerifyStatusPending
	}
	if showAll {
		f.VerifyStatus = ""
	}
	// 待核销只列仍然有效的提交（排除已作废记录）
	if f.VerifyStatus == model.VerifyStatusPending {
		f.Status = model.SubmissionStatusSubmitted
	}
	// 数据范围：管理员按部门范围；普通员工默认看本部门（本人+同事），
	// 但如果指定了表单且该表单档位只允许「本人 / 仅后台」核销，则只能看到自己的记录
	if !emp.IsAdminLike() {
		limited := false
		if q.FormID > 0 {
			if form, err := s.repos.Form.FindByID(q.FormID); err == nil {
				limited = verifyModeRank(s.EffectiveVerifyMode(form)) < verifyModeRank(model.VerifyModePeer)
			}
		}
		if path := strings.TrimSpace(emp.DeptPath); path != "" && !limited {
			f.DeptPath = path
		} else {
			f.EmployeeID = emp.ID
		}
	}
	list, total, err := s.repos.Submission.List(f, 0)
	if err != nil {
		return nil, 0, err
	}
	if list == nil {
		list = []model.FormSubmission{}
	}
	for i := range list {
		s.enrichVerify(emp, &list[i])
	}
	return list, total, nil
}

// Reject 核销驳回。
func (s *SubmissionService) Reject(emp *model.Employee, id uint64, remark string) (*model.FormSubmission, error) {
	if !emp.IsAdminLike() {
		return nil, apperr.Forbidden("仅管理员可操作")
	}
	if !s.setting.Bool(SwitchVerify, true) {
		return nil, apperr.Forbidden("核销功能已关闭")
	}
	sub, err := s.repos.Submission.FindByID(id)
	if err != nil {
		return nil, apperr.NotFound("记录不存在")
	}
	if scope := s.org.ScopeDeptPath(emp); scope != "" && !strings.HasPrefix(sub.DeptPath, scope) {
		return nil, apperr.Forbidden("无权操作其他部门的记录")
	}
	if sub.VerifyStatus == model.VerifyStatusPassed {
		return nil, apperr.Conflict("该记录已核销，不能驳回")
	}
	now := time.Now()
	updates := map[string]interface{}{
		"status":         model.SubmissionStatusRejected,
		"verify_status":  model.VerifyStatusRejected,
		"verify_by_id":   emp.ID,
		"verify_by_name": emp.Name,
		"verify_at":      now,
		"verify_remark":  remark,
	}
	if err := s.repos.Submission.Updates(id, updates); err != nil {
		return nil, err
	}
	return s.repos.Submission.FindByID(id)
}

// Cancel 作废记录。
func (s *SubmissionService) Cancel(emp *model.Employee, id uint64, reason string) error {
	sub, err := s.repos.Submission.FindByID(id)
	if err != nil {
		return apperr.NotFound("记录不存在")
	}
	if !s.canView(sub, emp) {
		return apperr.Forbidden("无权操作该记录")
	}
	if !emp.IsAdminLike() && sub.EmployeeID != emp.ID {
		return apperr.Forbidden("无权作废他人记录")
	}
	if sub.Status == model.SubmissionStatusVerified {
		return apperr.Conflict("已核销记录需先撤销核销")
	}
	if sub.Status == model.SubmissionStatusCanceled {
		return apperr.Conflict("该记录已作废")
	}
	now := time.Now()
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "未填写作废原因"
	}
	return s.repos.Submission.Updates(id, map[string]interface{}{
		"status":         model.SubmissionStatusCanceled,
		"cancel_at":      &now,
		"cancel_by_id":   emp.ID,
		"cancel_by_name": emp.Name,
		"cancel_reason":  reason,
		"remark":         reason,
	})
}

// Delete 删除记录（管理员）。
func (s *SubmissionService) Delete(emp *model.Employee, id uint64) error {
	sub, err := s.repos.Submission.FindByID(id)
	if err != nil {
		return apperr.NotFound("记录不存在")
	}
	if !emp.IsAdminLike() {
		return apperr.Forbidden("仅管理员可删除记录")
	}
	if scope := s.org.ScopeDeptPath(emp); scope != "" && !strings.HasPrefix(sub.DeptPath, scope) {
		return apperr.Forbidden("无权删除其他部门的数据")
	}
	return s.repos.Submission.Delete(id)
}

// Stats 后台统计。
func (s *SubmissionService) Stats() (*dto.Stats, error) {
	forms, err := s.repos.Form.ListAll()
	if err != nil {
		return nil, err
	}
	formCount := int64(len(forms))
	total, _ := s.repos.Submission.CountTotal()
	today, _ := s.repos.Submission.CountToday()
	pending, _ := s.repos.Submission.CountPending()
	empCount, _ := s.repos.Employee.Count()
	storeCount, _ := s.repos.Store.Count()

	trend, _ := s.repos.Submission.Trend(7)
	trendPoints := make([]dto.TrendPoint, 0, len(trend))
	for _, t := range trend {
		trendPoints = append(trendPoints, dto.TrendPoint{Date: t.Date, Count: t.Count})
	}
	counts, _ := s.repos.Submission.CountByForm(0)
	pendingByForm, _ := s.repos.Submission.CountPendingByForm()
	byForm := make([]dto.FormStatItem, 0, len(forms))
	for _, f := range forms {
		byForm = append(byForm, dto.FormStatItem{
			FormID: f.ID, Title: f.Title, Type: f.Type,
			Count: counts[f.ID], Pending: pendingByForm[f.ID],
		})
	}
	deptStats, _ := s.repos.Submission.GroupByDept(8)
	byDept := make([]dto.KeyValueItem, 0, len(deptStats))
	for _, d := range deptStats {
		byDept = append(byDept, dto.KeyValueItem{Name: d.Name, Count: d.Count})
	}

	return &dto.Stats{
		FormCount: formCount, SubmissionCount: total, TodayCount: today,
		PendingCount: pending, EmployeeCount: empCount, StoreCount: storeCount,
		Trend: trendPoints, ByForm: byForm, ByDept: byDept,
	}, nil
}

// MineSummary 我的提交概况。
type MineSummary struct {
	Total    int64 `json:"total"`
	Pending  int64 `json:"pending"`
	Verified int64 `json:"verified"`
	Rejected int64 `json:"rejected"`
	Canceled int64 `json:"canceled"`
}

// selfViewFormIDs 返回「允许员工查看本人记录」的表单 ID 列表。
// 全部表单都允许时返回 nil（表示不做 FormID 限制，避免多一次 IN 查询）。
func (s *SubmissionService) selfViewFormIDs() ([]uint64, error) {
	forms, err := s.repos.Form.ListAll()
	if err != nil {
		return nil, err
	}
	ids := make([]uint64, 0, len(forms))
	for i := range forms {
		if forms[i].AllowSelfView {
			ids = append(ids, forms[i].ID)
		}
	}
	if len(ids) == len(forms) {
		return nil, nil
	}
	return ids, nil
}

func (s *SubmissionService) MineSummary(emp *model.Employee) (*MineSummary, error) {
	filter := repository.SubmissionFilter{EmployeeID: emp.ID}
	if ids, err := s.selfViewFormIDs(); err == nil && ids != nil {
		filter.FormIDs = ids
	}
	list, err := s.repos.Submission.ListAll(filter, 0)
	if err != nil {
		return nil, err
	}
	sum := &MineSummary{Total: int64(len(list))}
	for _, it := range list {
		if it.IsCanceled() {
			sum.Canceled++
			continue
		}
		switch it.VerifyStatus {
		case model.VerifyStatusPending:
			sum.Pending++
		case model.VerifyStatusPassed:
			sum.Verified++
		case model.VerifyStatusRejected:
			sum.Rejected++
		}
	}
	return sum, nil
}

func padLevels(names []string, n int) []string {
	out := make([]string, n)
	for i := 0; i < n; i++ {
		if i < len(names) {
			out[i] = names[i]
		}
	}
	return out
}

func genVerifyCode() string {
	return fmt.Sprintf("HX%s%04d", time.Now().Format("060102"), rand.Intn(10000))
}

func parseUint(s string) (uint64, error) {
	var v uint64
	_, err := fmt.Sscanf(s, "%d", &v)
	return v, err
}
