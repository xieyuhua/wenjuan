package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
)

// 同步任务状态
const (
	SyncStatusIdle    = "idle"
	SyncStatusRunning = "running"
	SyncStatusSuccess = "success"
	SyncStatusFailed  = "failed"
)

// 同步阶段（前端进度条文案）
const (
	syncPhasePrepare = "准备中"
	syncPhaseDept    = "同步部门"
	syncPhaseUser    = "同步成员"
	syncPhaseDisable = "处理离职成员"
	syncPhaseDone    = "已完成"
)

// SyncProgress 企业微信通讯录同步进度快照（异步任务）
type SyncProgress struct {
	JobID          string      `json:"jobId"`
	Status         string      `json:"status"`
	Phase          string      `json:"phase"`
	Current        int         `json:"current"`
	Total          int         `json:"total"`
	Percent        int         `json:"percent"`
	Message        string      `json:"message"`
	DisableMissing bool        `json:"disableMissing"`
	StartedAt      string      `json:"startedAt"`
	FinishedAt     string      `json:"finishedAt"`
	DurationMs     int64       `json:"durationMs"`
	Result         *SyncResult `json:"result,omitempty"`
	Error          string      `json:"error,omitempty"`
}

// StartSyncFromWeCom 启动后台同步任务；已有任务在跑时直接返回该任务快照。
func (s *OrgService) StartSyncFromWeCom(disableMissing bool) (SyncProgress, error) {
	if s.wecom == nil || !s.wecom.Enabled() {
		return SyncProgress{Status: SyncStatusIdle}, apperr.BadRequest("未配置企业微信，无法同步通讯录")
	}
	s.syncMu.Lock()
	if s.syncJob != nil && s.syncJob.Status == SyncStatusRunning {
		snap := *s.syncJob
		s.syncMu.Unlock()
		return snap, nil
	}
	job := &SyncProgress{
		JobID:          fmt.Sprintf("sync-%d", time.Now().UnixNano()),
		Status:         SyncStatusRunning,
		Phase:          syncPhasePrepare,
		Message:        "正在连接企业微信…",
		Percent:        2,
		DisableMissing: disableMissing,
		StartedAt:      time.Now().Format("2006-01-02 15:04:05"),
	}
	s.syncJob = job
	snap := *job
	s.syncMu.Unlock()

	go s.runSyncJob(job.JobID, disableMissing)
	return snap, nil
}

// SyncProgressSnapshot 返回最近一次同步任务的进度。
func (s *OrgService) SyncProgressSnapshot() SyncProgress {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	if s.syncJob == nil {
		return SyncProgress{Status: SyncStatusIdle, Message: "尚未执行过同步"}
	}
	return *s.syncJob
}

// SyncBusy 是否正在同步。
func (s *OrgService) SyncBusy() bool {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	return s.syncJob != nil && s.syncJob.Status == SyncStatusRunning
}

func (s *OrgService) updateSyncJob(jobID string, fn func(p *SyncProgress)) {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()
	if s.syncJob == nil || s.syncJob.JobID != jobID {
		return
	}
	fn(s.syncJob)
}

func (s *OrgService) runSyncJob(jobID string, disableMissing bool) {
	started := time.Now()
	report := func(phase string, current, total int, message string) {
		s.updateSyncJob(jobID, func(p *SyncProgress) {
			p.Phase = phase
			p.Current = current
			p.Total = total
			p.Message = message
			p.Percent = syncPercent(phase, current, total)
		})
	}
	res, err := s.syncFromWeCom(disableMissing, report)
	dur := time.Since(started).Milliseconds()
	s.updateSyncJob(jobID, func(p *SyncProgress) {
		p.FinishedAt = time.Now().Format("2006-01-02 15:04:05")
		p.DurationMs = dur
		if err != nil {
			p.Status = SyncStatusFailed
			p.Error = err.Error()
			p.Phase = "同步失败"
			p.Message = err.Error()
			return
		}
		if res != nil {
			res.DurationMs = dur
			p.Result = res
			p.Message = fmt.Sprintf("同步完成：部门 新增 %d / 更新 %d，成员 新增 %d / 更新 %d%s（耗时 %.1fs）",
				res.DeptCreated, res.DeptUpdated, res.UserCreated, res.UserUpdated,
				disabledSuffix(res.UserDisabled), float64(dur)/1000)
		}
		p.Status = SyncStatusSuccess
		p.Phase = syncPhaseDone
		p.Percent = 100
	})
}

func disabledSuffix(n int) string {
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf(" / 停用 %d", n)
}

// syncPercent 把阶段进度换算成整体百分比：部门 5~30%，成员 30~95%，收尾 100%。
func syncPercent(phase string, current, total int) int {
	ratio := 0.0
	if total > 0 {
		ratio = float64(current) / float64(total)
		if ratio > 1 {
			ratio = 1
		}
	}
	switch phase {
	case syncPhaseDept:
		return 5 + int(ratio*25)
	case syncPhaseUser:
		return 30 + int(ratio*65)
	case syncPhaseDisable, syncPhaseDone:
		return 98
	}
	return 3
}

// syncFromWeCom 通讯录同步主流程（部门 → 成员 → 可选停用离职成员）。
// 同步策略：按企业微信 dept_id / UserID 匹配本地数据，命中则更新、缺失则新增；从不物理删除部门与成员。
func (s *OrgService) syncFromWeCom(disableMissing bool, report func(phase string, current, total int, msg string)) (*SyncResult, error) {
	if s.wecom == nil || !s.wecom.Enabled() {
		return nil, apperr.BadRequest("未配置企业微信，无法同步通讯录")
	}
	res := &SyncResult{}
	if report != nil {
		report(syncPhasePrepare, 0, 1, "正在拉取企业微信部门列表…")
	}
	wdepts, err := s.wecom.GetDeptList()
	if err != nil {
		return nil, apperr.Internal("获取企业微信部门失败: %v", err)
	}
	res.DeptTotal = len(wdepts)

	// 一次查出本地部门，建 wecom_dept_id 索引，避免逐条查库
	locals, err := s.repos.Dept.ListAll()
	if err != nil {
		return nil, err
	}
	byWeComDept := make(map[int64]*model.Department, len(locals))
	for i := range locals {
		if locals[i].WeComDeptID > 0 {
			byWeComDept[locals[i].WeComDeptID] = &locals[i]
		}
	}

	// 部门：先父后子（按返回的 ParentID 关系逐轮推进，避免依赖排序是否完整）
	wecomToLocal := make(map[int64]uint64, len(wdepts))
	handled := 0
	movedOrCreated := false
	pending := make([]WeComDept, len(wdepts))
	copy(pending, wdepts)
	for len(pending) > 0 {
		next := make([]WeComDept, 0, len(pending))
		progressed := false
		for _, wd := range pending {
			parentID := uint64(0)
			if wd.ParentID != 0 {
				if pid, ok := wecomToLocal[wd.ParentID]; ok {
					parentID = pid
				} else {
					next = append(next, wd)
					continue
				}
			}
			id, created, moved, err := s.applyWeComDept(wd, parentID, byWeComDept)
			if err != nil {
				return nil, err
			}
			wecomToLocal[wd.ID] = id
			byWeComDept[wd.ID] = &model.Department{ID: id, WeComDeptID: wd.ID, Name: wd.Name, ParentID: parentID}
			handled++
			progressed = true
			if created {
				res.DeptCreated++
				movedOrCreated = true
			} else {
				res.DeptUpdated++
				if moved {
					movedOrCreated = true
				}
			}
			if report != nil {
				report(syncPhaseDept, handled, len(wdepts), fmt.Sprintf("已处理部门 %d/%d：%s", handled, len(wdepts), wd.Name))
			}
		}
		if !progressed {
			// 父级不在本次返回列表中（已被删除/断链）→ 剩余按顶层处理，保证不卡死
			for _, wd := range next {
				id, created, moved, err := s.applyWeComDept(wd, 0, byWeComDept)
				if err != nil {
					return nil, err
				}
				wecomToLocal[wd.ID] = id
				handled++
				if created {
					res.DeptCreated++
				} else {
					res.DeptUpdated++
				}
				if moved {
					movedOrCreated = true
				}
				if report != nil {
					report(syncPhaseDept, handled, len(wdepts), fmt.Sprintf("已处理部门 %d/%d：%s", handled, len(wdepts), wd.Name))
				}
			}
			break
		}
		pending = next
	}
	if movedOrCreated {
		// 父级变化/新建后重算整棵树的 path 与 level
		if err := s.recalcDeptPaths(); err != nil {
			return nil, err
		}
	}

	// 成员：一次查出本地员工，建 wecom_user_id / 工号 / 用户名 索引
	emps, err := s.repos.Employee.ListAll()
	if err != nil {
		return nil, err
	}
	byWeComUser := make(map[string]*model.Employee, len(emps))
	byNo := make(map[string]*model.Employee, len(emps))
	byName := make(map[string]*model.Employee, len(emps))
	for i := range emps {
		e := &emps[i]
		if e.WeComUserID != nil && *e.WeComUserID != "" {
			byWeComUser[*e.WeComUserID] = e
		}
		if e.EmployeeNo != "" {
			byNo[e.EmployeeNo] = e
		}
		if e.Username != "" {
			byName[e.Username] = e
		}
	}

	seen := make(map[string]bool, len(emps))
	// 成员列表拉取失败的部门：这些部门的成员不能判定为「已移除」，避免接口抖动导致误停用
	failedDepts := make(map[uint64]bool)
	for i, wd := range wdepts {
		users, uerr := s.wecom.GetDeptUsers(wd.ID)
		if uerr != nil {
			failedDepts[wecomToLocal[wd.ID]] = true
		} else {
			localDeptID := wecomToLocal[wd.ID]
			for _, u := range users {
				if strings.TrimSpace(u.UserID) == "" {
					continue
				}
				seen[u.UserID] = true
				created, uerr := s.applyWeComUserIndexed(u, localDeptID, byWeComUser, byNo, byName)
				if uerr != nil {
					continue
				}
				if created {
					res.UserCreated++
				} else {
					res.UserUpdated++
				}
			}
		}
		if report != nil {
			report(syncPhaseUser, i+1, len(wdepts), fmt.Sprintf("已同步部门 %d/%d：%s", i+1, len(wdepts), wd.Name))
		}
	}
	res.UserTotal = len(seen)
	res.FailedDepts = len(failedDepts)

	// 可选：把企业微信里已不存在的成员停用（不物理删除，历史记录不受影响）
	// 安全策略：① 本次没拉到任何成员时一律不停用（防止接口异常导致误停用）
	//           ② 超级管理员 / 管理员账号永不停用
	//           ③ 只处理「所属部门在本次同步范围内」的成员
	if disableMissing && len(seen) > 0 && !s.wecom.Mock() {
		if report != nil {
			report(syncPhaseDisable, 0, 1, "正在停用企业微信中已移除的成员…")
		}
		syncedDepts := make(map[uint64]bool, len(wecomToLocal))
		for _, id := range wecomToLocal {
			syncedDepts[id] = true
		}
		for i := range emps {
			e := &emps[i]
			if e.WeComUserID == nil || *e.WeComUserID == "" || seen[*e.WeComUserID] {
				continue
			}
			if e.Status == model.StatusDisabled {
				continue
			}
			if e.Role == model.RoleSuperAdmin || e.Role == model.RoleAdmin {
				continue
			}
			if !syncedDepts[e.DeptID] {
				continue
			}
			if failedDepts[e.DeptID] {
				continue // 该部门成员列表拉取失败，不能判定成员已移除
			}
			if err := s.repos.Employee.Updates(e.ID, map[string]interface{}{"status": model.StatusDisabled}); err == nil {
				res.UserDisabled++
			}
		}
	}
	return res, nil
}

// applyWeComDept 落库单个企业微信部门，返回本地 ID / 是否新建 / 上级是否变化。
func (s *OrgService) applyWeComDept(wd WeComDept, parentID uint64, byWeComDept map[int64]*model.Department) (uint64, bool, bool, error) {
	if exist, ok := byWeComDept[wd.ID]; ok && exist.ID > 0 {
		moved := false
		changed := false
		if wd.Name != "" && exist.Name != wd.Name {
			exist.Name = wd.Name
			changed = true
		}
		if exist.ParentID != parentID {
			exist.ParentID = parentID
			moved = true
			changed = true
		}
		if changed {
			if err := s.repos.Dept.Save(exist); err != nil {
				return exist.ID, false, moved, err
			}
		}
		return exist.ID, false, moved, nil
	}
	d, err := s.CreateDept(dto.DeptUpsertReq{
		ParentID: parentID, Name: wd.Name, Status: model.StatusEnabled, WeComDeptID: wd.ID,
	})
	if err != nil {
		return 0, false, false, err
	}
	return d.ID, true, true, nil
}

// applyWeComUserIndexed 用内存索引匹配本地账号（wecom_user_id → 工号 → 用户名），命中即更新并绑定。
func (s *OrgService) applyWeComUserIndexed(u WeComUser, deptID uint64, byWeComUser, byNo, byName map[string]*model.Employee) (bool, error) {
	wecomID := u.UserID
	if e, ok := byWeComUser[wecomID]; ok {
		return false, s.applyWeComUser(e, u, wecomID, deptID)
	}
	if e, ok := byNo[wecomID]; ok {
		if err := s.applyWeComUser(e, u, wecomID, deptID); err != nil {
			return false, err
		}
		byWeComUser[wecomID] = e
		return false, nil
	}
	for _, uname := range []string{"wx_" + wecomID, wecomID} {
		if e, ok := byName[uname]; ok {
			if err := s.applyWeComUser(e, u, wecomID, deptID); err != nil {
				return false, err
			}
			byWeComUser[wecomID] = e
			return false, nil
		}
	}
	e := &model.Employee{
		Username:    s.uniqueEmployeeName(wecomID, byName),
		EmployeeNo:  wecomID,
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
		// 并发兜底：再按企业微信 ID / 工号查一次，命中则视为已存在
		if exist, ferr := s.repos.Employee.FindByWeComUserID(wecomID); ferr == nil {
			byWeComUser[wecomID] = exist
			return false, nil
		}
		if exist, ferr := s.repos.Employee.FindByEmployeeNo(wecomID); ferr == nil {
			byWeComUser[wecomID] = exist
			return false, nil
		}
		return false, err
	}
	byWeComUser[wecomID] = e
	byNo[e.EmployeeNo] = e
	byName[e.Username] = e
	return true, nil
}

// uniqueEmployeeName 生成不冲突的用户名：优先工号，被占用则追加 _2、_3…
func (s *OrgService) uniqueEmployeeName(base string, byName map[string]*model.Employee) string {
	base = strings.TrimSpace(base)
	if base == "" {
		base = fmt.Sprintf("wx_%d", time.Now().UnixNano())
	}
	if _, ok := byName[base]; !ok {
		return base
	}
	for i := 2; i <= 50; i++ {
		name := base + "_" + strconv.Itoa(i)
		if _, ok := byName[name]; !ok {
			return name
		}
	}
	return fmt.Sprintf("%s_%d", base, time.Now().UnixNano())
}

// recalcDeptPaths 按 parent_id 重算全部部门的 path / level。
func (s *OrgService) recalcDeptPaths() error {
	list, err := s.repos.Dept.ListAll()
	if err != nil {
		return err
	}
	children := make(map[uint64][]int, len(list))
	for i := range list {
		children[list[i].ParentID] = append(children[list[i].ParentID], i)
	}
	var walk func(parentID uint64, parentPath string, level int) error
	walk = func(parentID uint64, parentPath string, level int) error {
		for _, i := range children[parentID] {
			d := &list[i]
			path := parentPath + strconv.FormatUint(d.ID, 10) + "/"
			if d.Path != path || d.Level != level {
				d.Path = path
				d.Level = level
				if err := s.repos.Dept.Save(d); err != nil {
					return err
				}
			}
			if err := walk(d.ID, path, level+1); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(0, "/", 1)
}
