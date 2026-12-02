package repository

import (
	"strings"
	"time"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

type SubmissionRepo struct{ db *gorm.DB }

type SubmissionFilter struct {
	FormID uint64
	// FormIDs 限定表单范围（空表示不限）；用于按表单开关过滤（如「员工可查看本人记录」）
	FormIDs      []uint64
	EmployeeID   uint64
	DeptID       uint64
	DeptPath     string
	StoreID      uint64
	Status       string
	VerifyStatus string
	// ExcludeCanceled 排除已作废记录（待核销列表不该混入作废记录）
	ExcludeCanceled bool
	FormType        string
	Keyword         string
	StartTime       *time.Time
	EndTime         *time.Time
	Page            int
	PageSize        int
}

func (r *SubmissionRepo) DB() *gorm.DB { return r.db }

func (r *SubmissionRepo) applyFilter(q *gorm.DB, f SubmissionFilter) *gorm.DB {
	if f.FormID > 0 {
		q = q.Where("form_id = ?", f.FormID)
	}
	if len(f.FormIDs) > 0 {
		q = q.Where("form_id IN ?", f.FormIDs)
	}
	if f.FormType != "" {
		q = q.Where("form_type = ?", f.FormType)
	}
	if f.EmployeeID > 0 {
		q = q.Where("employee_id = ?", f.EmployeeID)
	}
	if f.DeptID > 0 {
		q = q.Where("dept_id = ?", f.DeptID)
	}
	if f.DeptPath != "" {
		q = q.Where("dept_path LIKE ?", f.DeptPath+"%")
	}
	if f.StoreID > 0 {
		q = q.Where("store_id = ?", f.StoreID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.ExcludeCanceled {
		q = q.Where("status <> ?", model.SubmissionStatusCanceled)
	}
	if f.VerifyStatus != "" {
		q = q.Where("verify_status = ?", f.VerifyStatus)
	}
	if f.Keyword != "" {
		like := "%" + strings.TrimSpace(f.Keyword) + "%"
		q = q.Where("employee_name LIKE ? OR mobile LIKE ? OR store_name LIKE ? OR verify_code LIKE ? OR form_title LIKE ?",
			like, like, like, like, like)
	}
	if f.StartTime != nil {
		q = q.Where("created_at >= ?", *f.StartTime)
	}
	if f.EndTime != nil {
		q = q.Where("created_at <= ?", *f.EndTime)
	}
	return q
}

func (r *SubmissionRepo) Create(s *model.FormSubmission) error { return r.db.Create(s).Error }

func (r *SubmissionRepo) FindByID(id uint64) (*model.FormSubmission, error) {
	var s model.FormSubmission
	if err := r.db.First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *SubmissionRepo) Updates(id uint64, m map[string]interface{}) error {
	return r.db.Model(&model.FormSubmission{}).Where("id = ?", id).Updates(m).Error
}

func (r *SubmissionRepo) Delete(id uint64) error {
	return r.db.Delete(&model.FormSubmission{}, id).Error
}

func (r *SubmissionRepo) List(f SubmissionFilter, limit int) ([]model.FormSubmission, int64, error) {
	q := r.applyFilter(r.db.Model(&model.FormSubmission{}), f)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.FormSubmission
	page, size := f.Page, f.PageSize
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	if limit > 0 {
		size = limit
	}
	err := q.Order("id DESC").Limit(size).Offset((page - 1) * size).Find(&list).Error
	return list, total, err
}

// ListAll 导出用：不分页。
func (r *SubmissionRepo) ListAll(f SubmissionFilter, limit int) ([]model.FormSubmission, error) {
	q := r.applyFilter(r.db.Model(&model.FormSubmission{}), f)
	if limit > 0 {
		q = q.Limit(limit)
	}
	var list []model.FormSubmission
	err := q.Order("id DESC").Find(&list).Error
	return list, err
}

// CountByForm 统计每个表单的提交数；employeeID>0 时只统计该员工的。
func (r *SubmissionRepo) CountByForm(employeeID uint64) (map[uint64]int64, error) {
	type row struct {
		FormID uint64
		Cnt    int64
	}
	q := r.db.Model(&model.FormSubmission{}).Select("form_id, COUNT(*) as cnt")
	if employeeID > 0 {
		q = q.Where("employee_id = ?", employeeID)
	}
	var rows []row
	if err := q.Group("form_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[uint64]int64, len(rows))
	for _, x := range rows {
		out[x.FormID] = x.Cnt
	}
	return out, nil
}

func (r *SubmissionRepo) CountPendingByForm() (map[uint64]int64, error) {
	type row struct {
		FormID uint64
		Cnt    int64
	}
	var rows []row
	err := r.db.Model(&model.FormSubmission{}).
		Select("form_id, COUNT(*) as cnt").
		Where("verify_status = ? AND status <> ?", model.VerifyStatusPending, model.SubmissionStatusCanceled).
		Group("form_id").Scan(&rows).Error
	out := make(map[uint64]int64, len(rows))
	for _, x := range rows {
		out[x.FormID] = x.Cnt
	}
	return out, err
}

func (r *SubmissionRepo) CountTotal() (int64, error) {
	var n int64
	err := r.db.Model(&model.FormSubmission{}).Count(&n).Error
	return n, err
}

func (r *SubmissionRepo) CountToday() (int64, error) {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var n int64
	err := r.db.Model(&model.FormSubmission{}).Where("created_at >= ?", start).Count(&n).Error
	return n, err
}

func (r *SubmissionRepo) CountPending() (int64, error) {
	var n int64
	err := r.db.Model(&model.FormSubmission{}).Where("verify_status = ? AND status <> ?", model.VerifyStatusPending, model.SubmissionStatusCanceled).Count(&n).Error
	return n, err
}

// Trend 近 n 天提交趋势。
func (r *SubmissionRepo) Trend(days int) ([]model.SubmissionTrend, error) {
	if days <= 0 {
		days = 7
	}
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(days - 1))
	type row struct {
		D   string
		Cnt int64
	}
	var rows []row
	err := r.db.Model(&model.FormSubmission{}).
		Select("DATE(created_at) as d, COUNT(*) as cnt").
		Where("created_at >= ?", start).
		Group("DATE(created_at)").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	exist := make(map[string]int64, len(rows))
	for _, x := range rows {
		exist[x.D] = x.Cnt
	}
	out := make([]model.SubmissionTrend, 0, days)
	for i := 0; i < days; i++ {
		d := start.AddDate(0, 0, i).Format("2006-01-02")
		out = append(out, model.SubmissionTrend{Date: d, Count: exist[d]})
	}
	return out, nil
}

// GroupByDept 按最细一级部门统计（三级 → 二级 → 一级兜底）。
func (r *SubmissionRepo) GroupByDept(limit int) ([]model.DeptStat, error) {
	var rows []model.DeptStat
	expr := "CASE WHEN dept_l3 <> '' THEN dept_l3 WHEN dept_l2 <> '' THEN dept_l2 ELSE dept_l1 END"
	q := r.db.Model(&model.FormSubmission{}).
		Select(expr + " as name, COUNT(*) as count").
		Where("dept_l1 <> ''").
		Group(expr).
		Order("count DESC")
	if limit > 0 {
		q = q.Limit(limit)
	}
	err := q.Scan(&rows).Error
	return rows, err
}
