package service

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/formfield"
	"formcenter/internal/repository"
)

// FormCard 前端表单卡片（含个人提交状态）
type FormCard struct {
	model.Form
	FieldCount int64  `json:"fieldCount"`
	CanSubmit  bool   `json:"canSubmit"`
	Submitted  bool   `json:"submitted"`
	SubmitHint string `json:"submitHint"`
	StateText  string `json:"stateText"` // 待填写 / 已提交 / 已截止 / 未开始 / 已停用
}

// FormService 表单定义与装修
type FormService struct {
	repos   *repository.Repos
	setting *SettingService
}

func NewFormService(repos *repository.Repos, setting *SettingService) *FormService {
	return &FormService{repos: repos, setting: setting}
}

var fieldKeyRe = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]{0,63}$`)

// ---------- 管理端 ----------

func (s *FormService) AdminList(q dto.FormQuery) ([]model.Form, int64, error) {
	q.Normalize()
	list, total, err := s.repos.Form.List(repository.FormFilter{
		Keyword: q.Keyword, Type: q.Type, Status: q.Status, Page: q.Page, PageSize: q.PageSize,
	})
	if err != nil {
		return nil, 0, err
	}
	counts, _ := s.repos.Submission.CountByForm(0)
	pending, _ := s.repos.Submission.CountPendingByForm()
	for i := range list {
		list[i].SubmissionCount = counts[list[i].ID]
		list[i].PendingCount = pending[list[i].ID]
	}
	return list, total, nil
}

// ---------- 用户端 ----------

// CardsForEmployee 返回当前用户可见的表单卡片列表。
func (s *FormService) CardsForEmployee(emp *model.Employee) ([]FormCard, error) {
	if !s.setting.Bool(SwitchFormCenter, true) {
		return nil, apperr.Forbidden("表单中心已关闭")
	}
	forms, err := s.repos.Form.ListEnabled()
	if err != nil {
		return nil, err
	}
	myCounts, _ := s.repos.Submission.CountByForm(emp.ID)
	cards := make([]FormCard, 0, len(forms))
	for i := range forms {
		f := forms[i]
		if !s.visibleTo(&f, emp) {
			continue
		}
		card := s.buildCard(&f, emp, myCounts[f.ID])
		cards = append(cards, card)
	}
	return cards, nil
}

// DetailForEmployee 表单详情（含字段定义）。
func (s *FormService) DetailForEmployee(emp *model.Employee, id uint64) (*FormCard, error) {
	f, err := s.repos.Form.FindByID(id)
	if err != nil {
		return nil, apperr.NotFound("表单不存在")
	}
	if !s.visibleTo(f, emp) {
		return nil, apperr.Forbidden("无权访问该表单")
	}
	myCounts, _ := s.repos.Submission.CountByForm(emp.ID)
	card := s.buildCard(f, emp, myCounts[f.ID])
	return &card, nil
}

// AdminGet 后台表单详情（含停用表单）。
func (s *FormService) AdminGet(id uint64) (*model.Form, error) {
	f, err := s.repos.Form.FindByID(id)
	if err != nil {
		return nil, apperr.NotFound("表单不存在")
	}
	counts, _ := s.repos.Submission.CountByForm(0)
	pending, _ := s.repos.Submission.CountPendingByForm()
	f.SubmissionCount = counts[f.ID]
	f.PendingCount = pending[f.ID]
	return f, nil
}

func (s *FormService) buildCard(f *model.Form, emp *model.Employee, myCount int64) FormCard {
	fields, _ := f.ParseFields()
	f.MySubCount = myCount
	card := FormCard{Form: *f, FieldCount: int64(len(fields))}
	card.Submitted = myCount > 0

	switch {
	case f.Status != model.StatusEnabled:
		card.CanSubmit = false
		card.StateText = "已停用"
		card.SubmitHint = "表单已停用"
	case f.StartAt != nil && time.Now().Before(*f.StartAt):
		card.CanSubmit = false
		card.StateText = "未开始"
		card.SubmitHint = "将于 " + f.StartAt.Format("01-02 15:04") + " 开放"
	case f.EndAt != nil && time.Now().After(*f.EndAt):
		card.CanSubmit = false
		card.StateText = "已截止"
		card.SubmitHint = "已于 " + f.EndAt.Format("01-02 15:04") + " 截止"
	case f.AdminOnly && !emp.IsAdminLike():
		card.CanSubmit = false
		card.StateText = "仅管理员"
		card.SubmitHint = "该表单仅管理员可提交"
	case !f.AllowMultiple && myCount > 0:
		card.CanSubmit = false
		card.StateText = "已提交"
		card.SubmitHint = "该表单每人限提交一次"
	case f.MaxSubmitPerUser > 0 && myCount >= int64(f.MaxSubmitPerUser):
		card.CanSubmit = false
		card.StateText = "已提交"
		card.SubmitHint = fmt.Sprintf("每人最多提交 %d 次", f.MaxSubmitPerUser)
	default:
		card.CanSubmit = true
		if myCount > 0 {
			card.StateText = "可再次提交"
		} else {
			card.StateText = "待填写"
		}
	}
	return card
}

// visibleTo 表单可见性：启用 + 部门范围。
func (s *FormService) visibleTo(f *model.Form, emp *model.Employee) bool {
	if f.Status != model.StatusEnabled {
		return false
	}
	scope := s.scopeDeptIDs(f)
	if len(scope) == 0 {
		return true
	}
	if emp == nil {
		return false
	}
	// 超管/管理员不受限制
	if emp.Role == model.RoleSuperAdmin || emp.Role == model.RoleAdmin {
		return true
	}
	chain := parsePathIDs(emp.DeptPath)
	if emp.DeptID > 0 {
		chain = append(chain, emp.DeptID)
	}
	for _, id := range chain {
		for _, sid := range scope {
			if id == sid {
				return true
			}
		}
	}
	return false
}

func (s *FormService) scopeDeptIDs(f *model.Form) []uint64 {
	if len(f.ScopeDeptIDs) == 0 {
		return nil
	}
	var ids []uint64
	if err := json.Unmarshal(f.ScopeDeptIDs, &ids); err != nil {
		return nil
	}
	return ids
}

// ---------- 增删改 ----------

func (s *FormService) Create(req dto.FormUpsertReq, operator *model.Employee) (*model.Form, error) {
	fields, err := s.normalizeFields(req.Fields)
	if err != nil {
		return nil, err
	}
	fieldsJSON, err := model.EncodeJSON(fields)
	if err != nil {
		return nil, err
	}
	scopeJSON, err := model.EncodeJSON(req.ScopeDeptIDs)
	if err != nil {
		return nil, err
	}
	exportMode, exportNosJSON, exportDeptJSON, err := s.normalizeRecordExport(req)
	if err != nil {
		return nil, err
	}
	startAt, err := parseTimePtr(req.StartAt)
	if err != nil {
		return nil, apperr.BadRequest("开始时间格式不正确")
	}
	endAt, err := parseTimePtr(req.EndAt)
	if err != nil {
		return nil, apperr.BadRequest("结束时间格式不正确")
	}
	if startAt != nil && endAt != nil && endAt.Before(*startAt) {
		return nil, apperr.BadRequest("结束时间不能早于开始时间")
	}

	f := &model.Form{
		Code:          s.buildCode(req.Type),
		Title:         strings.TrimSpace(req.Title),
		Subtitle:      req.Subtitle,
		Type:          req.Type,
		Description:   req.Description,
		IconURL:       req.IconURL,
		IconBg:        defaultStr(req.IconBg, "#e8f1ff"),
		CoverURL:      req.CoverURL,
		ThemeColor:    req.ThemeColor,
		Badge:         req.Badge,
		CardStyle:     defaultStr(req.CardStyle, "card"),
		Fields:        fieldsJSON,
		Status:        model.StatusEnabled,
		NeedVerify:    req.Type == model.FormTypeVerify,
		AllowMultiple: true,
		AllowSelfView: true,
		AllowExport:   true,
		RequireStore:  req.Type == model.FormTypeVerify,
		ScopeDeptIDs:  scopeJSON,

		RecordExportMode:    exportMode,
		RecordExportEmpNos:  exportNosJSON,
		RecordExportDeptIDs: exportDeptJSON,
		StartAt:             startAt,
		EndAt:               endAt,
		Sort:                req.Sort,
		CreatedBy:           operator.ID,
		CreatorName:         operator.Name,
	}
	applyFormSwitches(f, req)
	if err := s.repos.Form.Create(f); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *FormService) Update(id uint64, req dto.FormUpsertReq, operator *model.Employee) (*model.Form, error) {
	f, err := s.repos.Form.FindByID(id)
	if err != nil {
		return nil, apperr.NotFound("表单不存在")
	}
	fields, err := s.normalizeFields(req.Fields)
	if err != nil {
		return nil, err
	}
	fieldsJSON, err := model.EncodeJSON(fields)
	if err != nil {
		return nil, err
	}
	scopeJSON, err := model.EncodeJSON(req.ScopeDeptIDs)
	if err != nil {
		return nil, err
	}
	// 未携带导出权限字段时保持原值（避免旧客户端/其它保存路径把它重置为默认）
	if strings.TrimSpace(req.RecordExportMode) != "" || req.RecordExportEmpNos != nil || req.RecordExportDeptIDs != nil {
		exportMode, exportNosJSON, exportDeptJSON, err := s.normalizeRecordExport(req)
		if err != nil {
			return nil, err
		}
		f.RecordExportMode = exportMode
		f.RecordExportEmpNos = exportNosJSON
		f.RecordExportDeptIDs = exportDeptJSON
	}
	startAt, err := parseTimePtr(req.StartAt)
	if err != nil {
		return nil, apperr.BadRequest("开始时间格式不正确")
	}
	endAt, err := parseTimePtr(req.EndAt)
	if err != nil {
		return nil, apperr.BadRequest("结束时间格式不正确")
	}
	if startAt != nil && endAt != nil && endAt.Before(*startAt) {
		return nil, apperr.BadRequest("结束时间不能早于开始时间")
	}

	f.Title = strings.TrimSpace(req.Title)
	f.Subtitle = req.Subtitle
	f.Type = req.Type
	f.Description = req.Description
	f.IconURL = req.IconURL
	f.IconBg = defaultStr(req.IconBg, "#e8f1ff")
	f.CoverURL = req.CoverURL
	f.ThemeColor = req.ThemeColor
	f.Badge = req.Badge
	f.CardStyle = defaultStr(req.CardStyle, "card")
	f.Fields = fieldsJSON
	f.ScopeDeptIDs = scopeJSON
	f.StartAt = startAt
	f.EndAt = endAt
	f.Sort = req.Sort
	applyFormSwitches(f, req)
	if err := s.repos.Form.Save(f); err != nil {
		return nil, err
	}
	return f, nil
}

// normalizeRecordExport 归一员工端「表单提交记录」查看 / 导出权限。
// 返回 mode、工号数组 JSON、部门 ID 数组 JSON。
// mode=all 清空；employee 至少一个工号；dept 至少一个工号或部门；off 保留配置方便下次切回。
func (s *FormService) normalizeRecordExport(req dto.FormUpsertReq) (string, model.JSONRaw, model.JSONRaw, error) {
	mode := strings.ToLower(strings.TrimSpace(req.RecordExportMode))
	switch mode {
	case model.RecordExportEmployee, model.RecordExportDept, model.RecordExportOff:
	case model.RecordExportAll, "":
		mode = model.RecordExportAll
	default:
		return "", nil, nil, apperr.BadRequest("员工端记录导出权限取值不合法：%s", req.RecordExportMode)
	}

	seen := make(map[string]struct{}, len(req.RecordExportEmpNos))
	nos := make([]string, 0, len(req.RecordExportEmpNos))
	for _, it := range req.RecordExportEmpNos {
		no := strings.TrimSpace(it)
		if no == "" {
			continue
		}
		key := strings.ToLower(no)
		if _, dup := seen[key]; dup {
			continue
		}
		seen[key] = struct{}{}
		nos = append(nos, no)
	}

	deptSeen := make(map[uint64]struct{}, len(req.RecordExportDeptIDs))
	deptIDs := make([]uint64, 0, len(req.RecordExportDeptIDs))
	for _, id := range req.RecordExportDeptIDs {
		if id == 0 {
			continue
		}
		if _, dup := deptSeen[id]; dup {
			continue
		}
		deptSeen[id] = struct{}{}
		deptIDs = append(deptIDs, id)
	}

	switch mode {
	case model.RecordExportEmployee:
		if len(nos) == 0 {
			return "", nil, nil, apperr.BadRequest("选择「仅指定工号」时，请至少填写一个工号")
		}
	case model.RecordExportDept:
		if len(nos) == 0 && len(deptIDs) == 0 {
			return "", nil, nil, apperr.BadRequest("选择「指定部门」时，请至少选择一个部门或填写一个工号")
		}
	case model.RecordExportAll:
		nos, deptIDs = nil, nil
	}

	nosRaw, err := model.EncodeJSON(nos)
	if err != nil {
		return "", nil, nil, err
	}
	deptRaw, err := model.EncodeJSON(deptIDs)
	if err != nil {
		return "", nil, nil, err
	}
	return mode, nosRaw, deptRaw, nil
}

// CheckRecordExportAccess 员工端记录查看 / 导出的完整校验：
// ① 表单本身对该员工可见（启用 + 部门范围）；② 表单的导出权限档位允许。
// 管理员 / 超管豁免（后台始终可导出）。
func (s *FormService) CheckRecordExportAccess(f *model.Form, emp *model.Employee) error {
	if f == nil || emp == nil {
		return apperr.Forbidden("无权访问该表单")
	}
	if emp.IsAdminLike() {
		return nil
	}
	if !s.visibleTo(f, emp) {
		return apperr.Forbidden("无权访问该表单")
	}
	if !s.RecordExportAllowed(f, emp) {
		return apperr.Forbidden("没有该表单记录查看 / 导出权限，请联系管理员")
	}
	return nil
}

// RecordExportAllowed 当前员工能否在员工端查看 / 导出该表单的全部提交记录。
// 管理员与超管不受该限制（后台始终可导出）。
func (s *FormService) RecordExportAllowed(f *model.Form, emp *model.Employee) bool {
	if f == nil || emp == nil {
		return false
	}
	if emp.IsAdminLike() {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(f.RecordExportMode)) {
	case model.RecordExportOff:
		return false
	case model.RecordExportEmployee:
		return f.HasRecordExporter(emp.EmployeeNo)
	case model.RecordExportDept:
		// 指定工号 或 指定部门（含下级）命中其一即可
		if f.HasRecordExporter(emp.EmployeeNo) {
			return true
		}
		return s.inExportDepts(f.RecordExportDeptIDList(), emp)
	default:
		return true
	}
}

// inExportDepts 员工是否属于指定部门或其下级部门（按 dept_path 前缀匹配）。
func (s *FormService) inExportDepts(deptIDs []uint64, emp *model.Employee) bool {
	if emp == nil || len(deptIDs) == 0 {
		return false
	}
	chain := parsePathIDs(emp.DeptPath)
	if emp.DeptID > 0 {
		chain = append(chain, emp.DeptID)
	}
	set := make(map[uint64]struct{}, len(deptIDs))
	for _, id := range deptIDs {
		set[id] = struct{}{}
	}
	for _, id := range chain {
		if _, ok := set[id]; ok {
			return true
		}
	}
	return false
}

func applyFormSwitches(f *model.Form, req dto.FormUpsertReq) {
	if req.Status != nil {
		f.Status = *req.Status
	}
	if req.NeedVerify != nil {
		f.NeedVerify = *req.NeedVerify
	}
	if req.AllowMultiple != nil {
		f.AllowMultiple = *req.AllowMultiple
	}
	if req.MaxSubmitPerUser != nil {
		f.MaxSubmitPerUser = *req.MaxSubmitPerUser
	}
	if req.AllowSelfView != nil {
		f.AllowSelfView = *req.AllowSelfView
	}
	if req.AllowExport != nil {
		f.AllowExport = *req.AllowExport
	}
	if req.RequireStore != nil {
		f.RequireStore = *req.RequireStore
	}
	if req.AdminOnly != nil {
		f.AdminOnly = *req.AdminOnly
	}
	if req.VerifyMode != "" {
		if !model.IsValidVerifyMode(req.VerifyMode) {
			req.VerifyMode = model.VerifyModeAdmin
		}
		f.VerifyMode = req.VerifyMode
	} else {
		f.VerifyMode = model.VerifyModeFollow
	}
	if f.Type == model.FormTypeVerify {
		f.NeedVerify = true
	}
}

// SetStatus 表单开关。
func (s *FormService) SetStatus(id uint64, status int8) error {
	if status != model.StatusEnabled && status != model.StatusDisabled {
		return apperr.BadRequest("状态值不合法")
	}
	if _, err := s.repos.Form.FindByID(id); err != nil {
		return apperr.NotFound("表单不存在")
	}
	return s.repos.Form.Updates(id, map[string]interface{}{"status": status})
}

// Delete 删除表单；force=true 时连带删除提交记录。
func (s *FormService) Delete(id uint64, force bool) error {
	if _, err := s.repos.Form.FindByID(id); err != nil {
		return apperr.NotFound("表单不存在")
	}
	count, err := s.repos.Submission.CountByForm(0)
	if err != nil {
		return err
	}
	if n := count[id]; n > 0 && !force {
		return apperr.Conflict("该表单已有 %d 条提交记录，请先停用或确认连带删除", n)
	}
	if force {
		if err := s.repos.Submission.DB().Where("form_id = ?", id).Delete(&model.FormSubmission{}).Error; err != nil {
			return err
		}
	}
	return s.repos.Form.Delete(id)
}

// ---------- 字段处理 ----------

func (s *FormService) normalizeFields(in []model.FormField) ([]model.FormField, error) {
	out := make([]model.FormField, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for i, f := range in {
		key := strings.TrimSpace(f.Key)
		if key == "" {
			key = fmt.Sprintf("f_%d", i+1)
		}
		if !fieldKeyRe.MatchString(key) {
			return nil, apperr.BadRequest("字段标识「%s」不合法，需以字母开头，仅含字母数字下划线", key)
		}
		if _, dup := seen[key]; dup {
			return nil, apperr.BadRequest("字段标识「%s」重复", key)
		}
		seen[key] = struct{}{}
		if strings.TrimSpace(f.Label) == "" {
			return nil, apperr.BadRequest("第 %d 个字段缺少名称", i+1)
		}
		if _, ok := formfield.KnownTypes()[f.Type]; !ok {
			return nil, apperr.BadRequest("字段「%s」类型不支持：%s", f.Label, f.Type)
		}
		if formfield.IsOptionType(f.Type) && len(f.Options) == 0 {
			return nil, apperr.BadRequest("字段「%s」需要至少一个选项", f.Label)
		}
		if formfield.IsOptionType(f.Type) {
			for j := range f.Options {
				f.Options[j].Label = strings.TrimSpace(f.Options[j].Label)
				if f.Options[j].Value == "" {
					f.Options[j].Value = f.Options[j].Label
				}
			}
		}
		if f.Type == formfield.TypeImage && f.Rules.MaxCount <= 0 {
			f.Rules.MaxCount = 9
		}
		f.Key = key
		f.Label = strings.TrimSpace(f.Label)
		f.Sort = i + 1
		if f.Width == "" {
			f.Width = "full"
		}
		out = append(out, f)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Sort < out[j].Sort })
	return out, nil
}

func (s *FormService) buildCode(formType string) string {
	prefix := "C"
	if formType == model.FormTypeVerify {
		prefix = "V"
	}
	base := fmt.Sprintf("%s%s", prefix, time.Now().Format("20060102150405"))
	code := base
	for i := 1; i < 50; i++ {
		if _, err := s.repos.Form.FindByCode(code); err != nil {
			return code
		}
		code = fmt.Sprintf("%s_%d", base, i)
	}
	return fmt.Sprintf("%s_%d", base, time.Now().UnixNano())
}

func defaultStr(v, def string) string {
	if strings.TrimSpace(v) == "" {
		return def
	}
	return v
}
