package repository

import (
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"formcenter/internal/model"
)

// ErrNotFound 统一未找到错误，service 层据此转为业务错误。
var ErrNotFound = gorm.ErrRecordNotFound

type Repos struct {
	Employee   *EmployeeRepo
	Dept       *DeptRepo
	Store      *StoreRepo
	Form       *FormRepo
	Submission *SubmissionRepo
	Setting    *SettingRepo
	Log        *LogRepo
	Attachment *AttachmentRepo
	Workbench  *WorkbenchRepo
	Plugin     *PluginRepo
	Booking    *BookingRepo
}

func New(db *gorm.DB) *Repos {
	return &Repos{
		Employee:   &EmployeeRepo{db: db},
		Dept:       &DeptRepo{db: db},
		Store:      &StoreRepo{db: db},
		Form:       &FormRepo{db: db},
		Submission: &SubmissionRepo{db: db},
		Setting:    &SettingRepo{db: db},
		Log:        &LogRepo{db: db},
		Attachment: &AttachmentRepo{db: db},
		Workbench:  &WorkbenchRepo{db: db},
		Plugin:     &PluginRepo{db: db},
		Booking:    &BookingRepo{db: db},
	}
}

// IsNotFound 判断是否记录不存在。
func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}

// ---------- 员工 ----------

type EmployeeRepo struct{ db *gorm.DB }

type EmployeeFilter struct {
	Keyword      string
	DeptID       uint64
	DeptPath     string
	StoreID      uint64
	StoreCode    string
	PositionCode string
	Role         string
	Status       *int8
	Page         int
	PageSize     int
}

func (r *EmployeeRepo) DB() *gorm.DB { return r.db }

func (r *EmployeeRepo) FindByID(id uint64) (*model.Employee, error) {
	var e model.Employee
	if err := r.db.First(&e, id).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *EmployeeRepo) FindByUsername(username string) (*model.Employee, error) {
	var e model.Employee
	if err := r.db.Where("username = ?", username).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *EmployeeRepo) FindByWeComUserID(uid string) (*model.Employee, error) {
	var e model.Employee
	if err := r.db.Where("wecom_user_id = ?", uid).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

// FindByEmployeeNo 按工号查员工（门店人员导入时用于匹配已有账号）。
func (r *EmployeeRepo) FindByEmployeeNo(no string) (*model.Employee, error) {
	var e model.Employee
	if err := r.db.Where("employee_no = ?", no).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

// FindByMobile 按手机号查员工。
func (r *EmployeeRepo) FindByMobile(mobile string) (*model.Employee, error) {
	var e model.Employee
	if err := r.db.Where("mobile = ?", mobile).First(&e).Error; err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *EmployeeRepo) Create(e *model.Employee) error { return r.db.Create(e).Error }

func (r *EmployeeRepo) Save(e *model.Employee) error { return r.db.Save(e).Error }

func (r *EmployeeRepo) Updates(id uint64, m map[string]interface{}) error {
	return r.db.Model(&model.Employee{}).Where("id = ?", id).Updates(m).Error
}

func (r *EmployeeRepo) List(f EmployeeFilter) ([]model.Employee, int64, error) {
	q := r.db.Model(&model.Employee{})
	if f.Keyword != "" {
		kw := "%" + strings.TrimSpace(f.Keyword) + "%"
		q = q.Where("name LIKE ? OR username LIKE ? OR mobile LIKE ? OR employee_no LIKE ?", kw, kw, kw, kw)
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
	if f.StoreCode != "" {
		q = q.Where("store_code = ?", f.StoreCode)
	}
	if f.PositionCode != "" {
		q = q.Where("position_code = ?", f.PositionCode)
	}
	if f.Role != "" {
		q = q.Where("role = ?", f.Role)
	}
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.Employee
	offset := (f.Page - 1) * f.PageSize
	if err := q.Order("id ASC").Limit(f.PageSize).Offset(offset).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *EmployeeRepo) ListAll() ([]model.Employee, error) {
	var list []model.Employee
	if err := r.db.Order("id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *EmployeeRepo) Count() (int64, error) {
	var n int64
	err := r.db.Model(&model.Employee{}).Where("status = ?", model.StatusEnabled).Count(&n).Error
	return n, err
}

func (r *EmployeeRepo) CountByDept() (map[uint64]int64, error) {
	type row struct {
		DeptID uint64
		Cnt    int64
	}
	var rows []row
	err := r.db.Model(&model.Employee{}).
		Select("dept_id as dept_id, COUNT(*) as cnt").
		Where("status = ?", model.StatusEnabled).
		Group("dept_id").Scan(&rows).Error
	out := make(map[uint64]int64, len(rows))
	for _, x := range rows {
		out[x.DeptID] = x.Cnt
	}
	return out, err
}

// ---------- 部门 ----------

type DeptRepo struct{ db *gorm.DB }

func (r *DeptRepo) DB() *gorm.DB { return r.db }

func (r *DeptRepo) ListAll() ([]model.Department, error) {
	var list []model.Department
	err := r.db.Order("level ASC, sort ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *DeptRepo) ListEnabled() ([]model.Department, error) {
	var list []model.Department
	err := r.db.Where("status = ?", model.StatusEnabled).Order("level ASC, sort ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *DeptRepo) FindByID(id uint64) (*model.Department, error) {
	var d model.Department
	if err := r.db.First(&d, id).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *DeptRepo) FindByPath(path string) ([]model.Department, error) {
	var list []model.Department
	err := r.db.Where("path LIKE ?", path+"%").Order("level ASC, sort ASC").Find(&list).Error
	return list, err
}

// FindByEnterpriseCode 按 企业编码 + 区域编码 查部门（导入/导出关联用）。
func (r *DeptRepo) FindByEnterpriseCode(enterpriseCode, code string) (*model.Department, error) {
	var d model.Department
	if err := r.db.Where("enterprise_code = ? AND code = ?", enterpriseCode, code).First(&d).Error; err != nil {
		return nil, err
	}
	return &d, nil
}

func (r *DeptRepo) Create(d *model.Department) error { return r.db.Create(d).Error }

func (r *DeptRepo) Save(d *model.Department) error { return r.db.Save(d).Error }

func (r *DeptRepo) Delete(id uint64) error {
	return r.db.Delete(&model.Department{}, id).Error
}

func (r *DeptRepo) HasChildren(id uint64) (bool, error) {
	var n int64
	if err := r.db.Model(&model.Department{}).Where("parent_id = ?", id).Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

func (r *DeptRepo) CountEmployees(deptID uint64, includeChildren bool, path string) (int64, error) {
	q := r.db.Model(&model.Employee{})
	if includeChildren && path != "" {
		q = q.Where("dept_path LIKE ?", path+"%")
	} else {
		q = q.Where("dept_id = ?", deptID)
	}
	var n int64
	err := q.Count(&n).Error
	return n, err
}

// ---------- 门店 ----------

type StoreRepo struct{ db *gorm.DB }

type StoreFilter struct {
	Keyword  string
	Region   string
	AreaCode string
	Status   *int8
	DeptID   uint64
	Page     int
	PageSize int
}

func (r *StoreRepo) DB() *gorm.DB { return r.db }

// Search 门店下拉搜索：按名称/编码/城市模糊匹配，仅返回启用门店。
func (r *StoreRepo) Search(keyword string, limit int) ([]model.Store, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	q := r.db.Model(&model.Store{}).Where("status = ?", model.StatusEnabled)
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("name LIKE ? OR code LIKE ? OR city LIKE ? OR region LIKE ? OR short_name LIKE ?", like, like, like, like, like)
	}
	var list []model.Store
	err := q.Order("sort ASC, id ASC").Limit(limit).Find(&list).Error
	return list, err
}

func (r *StoreRepo) List(f StoreFilter) ([]model.Store, int64, error) {
	q := r.db.Model(&model.Store{})
	if f.Keyword != "" {
		like := "%" + strings.TrimSpace(f.Keyword) + "%"
		q = q.Where("name LIKE ? OR code LIKE ? OR city LIKE ? OR manager LIKE ? OR area_code LIKE ?", like, like, like, like, like)
	}
	if f.Region != "" {
		q = q.Where("region = ?", f.Region)
	}
	if f.AreaCode != "" {
		q = q.Where("area_code = ?", f.AreaCode)
	}
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	if f.DeptID > 0 {
		q = q.Where("dept_id = ?", f.DeptID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.Store
	offset := (f.Page - 1) * f.PageSize
	err := q.Order("sort ASC, id ASC").Limit(f.PageSize).Offset(offset).Find(&list).Error
	return list, total, err
}

func (r *StoreRepo) FindByID(id uint64) (*model.Store, error) {
	var s model.Store
	if err := r.db.First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *StoreRepo) FindByCode(code string) (*model.Store, error) {
	var s model.Store
	if err := r.db.Where("code = ?", code).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *StoreRepo) FindByName(name string) (*model.Store, error) {
	var s model.Store
	if err := r.db.Where("name = ?", name).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// FindByEnterpriseCode 按 企业编码 + 门店编码 查门店（导入/导出关联用）。
func (r *StoreRepo) FindByEnterpriseCode(enterpriseCode, code string) (*model.Store, error) {
	var s model.Store
	if err := r.db.Where("enterprise_code = ? AND code = ?", enterpriseCode, code).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// ListAll 全量门店（导出核查用）。
func (r *StoreRepo) ListAll() ([]model.Store, error) {
	var list []model.Store
	err := r.db.Order("enterprise_code ASC, sort ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *StoreRepo) Create(s *model.Store) error { return r.db.Create(s).Error }

func (r *StoreRepo) Save(s *model.Store) error { return r.db.Save(s).Error }

func (r *StoreRepo) Updates(id uint64, m map[string]interface{}) error {
	return r.db.Model(&model.Store{}).Where("id = ?", id).Updates(m).Error
}

func (r *StoreRepo) Delete(id uint64) error {
	return r.db.Delete(&model.Store{}, id).Error
}

func (r *StoreRepo) Regions() ([]string, error) {
	var list []string
	err := r.db.Model(&model.Store{}).Where("region <> ''").Distinct().Pluck("region", &list).Error
	return list, err
}

func (r *StoreRepo) Count() (int64, error) {
	var n int64
	err := r.db.Model(&model.Store{}).Where("status = ?", model.StatusEnabled).Count(&n).Error
	return n, err
}

// ---------- 表单 ----------

type FormRepo struct{ db *gorm.DB }

type FormFilter struct {
	Keyword  string
	Type     string
	Status   *int8
	Page     int
	PageSize int
}

func (r *FormRepo) DB() *gorm.DB { return r.db }

func (r *FormRepo) List(f FormFilter) ([]model.Form, int64, error) {
	q := r.db.Model(&model.Form{})
	if f.Keyword != "" {
		like := "%" + strings.TrimSpace(f.Keyword) + "%"
		q = q.Where("title LIKE ? OR subtitle LIKE ?", like, like)
	}
	if f.Type != "" {
		q = q.Where("type = ?", f.Type)
	}
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.Form
	offset := (f.Page - 1) * f.PageSize
	err := q.Order("sort ASC, id DESC").Limit(f.PageSize).Offset(offset).Find(&list).Error
	return list, total, err
}

func (r *FormRepo) ListAll() ([]model.Form, error) {
	var list []model.Form
	err := r.db.Order("sort ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *FormRepo) ListEnabled() ([]model.Form, error) {
	var list []model.Form
	err := r.db.Where("status = ?", model.StatusEnabled).Order("sort ASC, id DESC").Find(&list).Error
	return list, err
}

func (r *FormRepo) FindByID(id uint64) (*model.Form, error) {
	var f model.Form
	if err := r.db.First(&f, id).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FormRepo) FindByCode(code string) (*model.Form, error) {
	var f model.Form
	if err := r.db.Where("code = ?", code).First(&f).Error; err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FormRepo) CountByCodePrefix(prefix string) (int64, error) {
	var n int64
	err := r.db.Model(&model.Form{}).Where("code LIKE ?", prefix+"%").Count(&n).Error
	return n, err
}

func (r *FormRepo) Create(f *model.Form) error { return r.db.Create(f).Error }

func (r *FormRepo) Save(f *model.Form) error { return r.db.Save(f).Error }

func (r *FormRepo) Updates(id uint64, m map[string]interface{}) error {
	return r.db.Model(&model.Form{}).Where("id = ?", id).Updates(m).Error
}

func (r *FormRepo) Delete(id uint64) error { return r.db.Delete(&model.Form{}, id).Error }

// ---------- 提交记录 ----------

type SubmissionRepo struct{ db *gorm.DB }

type SubmissionFilter struct {
	FormID       uint64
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

// ---------- 设置 ----------

type SettingRepo struct{ db *gorm.DB }

func (r *SettingRepo) DB() *gorm.DB { return r.db }

func (r *SettingRepo) All() ([]model.Setting, error) {
	var list []model.Setting
	err := r.db.Order("id ASC").Find(&list).Error
	return list, err
}

func (r *SettingRepo) Get(key string) (*model.Setting, error) {
	var s model.Setting
	if err := r.db.Where("item_key = ?", key).First(&s).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// Upsert 批量写入设置。
func (r *SettingRepo) Upsert(items []model.Setting) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, it := range items {
			var exist model.Setting
			err := tx.Where("item_key = ?", it.Key).First(&exist).Error
			if err != nil && !IsNotFound(err) {
				return err
			}
			if IsNotFound(err) {
				if err := tx.Create(&it).Error; err != nil {
					return err
				}
				continue
			}
			updates := map[string]interface{}{
				"value":      it.Value,
				"value_type": it.ValueType,
				"group_name": it.Group,
				"remark":     it.Remark,
				"updated_by": it.UpdatedBy,
			}
			if err := tx.Model(&model.Setting{}).Where("id = ?", exist.ID).Updates(updates).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// ---------- 操作日志 ----------

type LogRepo struct{ db *gorm.DB }

func (r *LogRepo) Create(l *model.OperationLog) error { return r.db.Create(l).Error }

func (r *LogRepo) List(keyword, module string, page, pageSize int) ([]model.OperationLog, int64, error) {
	q := r.db.Model(&model.OperationLog{})
	if keyword != "" {
		like := "%" + strings.TrimSpace(keyword) + "%"
		q = q.Where("employee_name LIKE ? OR action LIKE ? OR target LIKE ?", like, like, like)
	}
	if module != "" {
		q = q.Where("module = ?", module)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.OperationLog
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	err := q.Order("id DESC").Limit(pageSize).Offset((page - 1) * pageSize).Find(&list).Error
	return list, total, err
}

// ---------- 附件 ----------

type AttachmentRepo struct{ db *gorm.DB }

func (r *AttachmentRepo) Create(a *model.Attachment) error { return r.db.Create(a).Error }

func (r *AttachmentRepo) FindByID(id uint64) (*model.Attachment, error) {
	var a model.Attachment
	if err := r.db.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

// ---------- 工作台（分类 + 入口） ----------

type WorkbenchRepo struct{ db *gorm.DB }

func (r *WorkbenchRepo) DB() *gorm.DB { return r.db }

// Categories 分类列表（enabledOnly=true 只返回启用的，按 sort,id 排序）。
func (r *WorkbenchRepo) Categories(enabledOnly bool) ([]model.WorkbenchCategory, error) {
	q := r.db.Model(&model.WorkbenchCategory{})
	if enabledOnly {
		q = q.Where("status = ?", model.StatusEnabled)
	}
	var list []model.WorkbenchCategory
	err := q.Order("sort ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *WorkbenchRepo) FindCategory(id uint64) (*model.WorkbenchCategory, error) {
	var c model.WorkbenchCategory
	if err := r.db.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *WorkbenchRepo) CreateCategory(c *model.WorkbenchCategory) error { return r.db.Create(c).Error }

func (r *WorkbenchRepo) SaveCategory(c *model.WorkbenchCategory) error { return r.db.Save(c).Error }

func (r *WorkbenchRepo) DeleteCategory(id uint64) error {
	return r.db.Delete(&model.WorkbenchCategory{}, id).Error
}

func (r *WorkbenchRepo) CountAppsByCategory(categoryID uint64) (int64, error) {
	var n int64
	err := r.db.Model(&model.WorkbenchApp{}).Where("category_id = ?", categoryID).Count(&n).Error
	return n, err
}

// Apps 入口列表（enabledOnly=true 只返回启用的；keyword 匹配名称/地址/分类名）。
func (r *WorkbenchRepo) Apps(enabledOnly bool, keyword string) ([]model.WorkbenchApp, error) {
	q := r.db.Model(&model.WorkbenchApp{})
	if enabledOnly {
		q = q.Where("status = ?", model.StatusEnabled)
	}
	if kw := strings.TrimSpace(keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("name LIKE ? OR url LIKE ? OR category_name LIKE ? OR remark LIKE ?", like, like, like, like)
	}
	var list []model.WorkbenchApp
	err := q.Order("sort ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *WorkbenchRepo) FindApp(id uint64) (*model.WorkbenchApp, error) {
	var a model.WorkbenchApp
	if err := r.db.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *WorkbenchRepo) CreateApp(a *model.WorkbenchApp) error { return r.db.Create(a).Error }

func (r *WorkbenchRepo) SaveApp(a *model.WorkbenchApp) error { return r.db.Save(a).Error }

func (r *WorkbenchRepo) DeleteApp(id uint64) error {
	return r.db.Delete(&model.WorkbenchApp{}, id).Error
}

// UpdateAppSort 批量更新排序（可同时改分类）。
func (r *WorkbenchRepo) UpdateAppSort(id uint64, categoryID uint64, sort int) error {
	m := map[string]interface{}{"sort": sort}
	if categoryID > 0 {
		m["category_id"] = categoryID
	}
	return r.db.Model(&model.WorkbenchApp{}).Where("id = ?", id).Updates(m).Error
}

func (r *WorkbenchRepo) UpdateCategorySort(id uint64, sort int) error {
	return r.db.Model(&model.WorkbenchCategory{}).Where("id = ?", id).Update("sort", sort).Error
}

func (r *WorkbenchRepo) IncrAppClick(id uint64) error {
	return r.db.Model(&model.WorkbenchApp{}).Where("id = ?", id).
		Update("click_count", gorm.Expr("click_count + 1")).Error
}

// CountApps 入口总数（概览统计用）。
func (r *WorkbenchRepo) CountApps() (int64, error) {
	var n int64
	err := r.db.Model(&model.WorkbenchApp{}).Where("status = ?", model.StatusEnabled).Count(&n).Error
	return n, err
}

// ---------- 插件模块 ----------

type PluginRepo struct{ db *gorm.DB }

func (r *PluginRepo) DB() *gorm.DB { return r.db }

// List 模块列表（enabledOnly 只返回启用模块，按 sort、id 排序）。
func (r *PluginRepo) List(enabledOnly bool) ([]model.PluginModule, error) {
	var list []model.PluginModule
	q := r.db.Order("sort asc, id asc")
	if enabledOnly {
		q = q.Where("status = ?", model.StatusEnabled)
	}
	if err := q.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *PluginRepo) Find(id uint64) (*model.PluginModule, error) {
	var m model.PluginModule
	if err := r.db.First(&m, id).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *PluginRepo) FindByKey(key string) (*model.PluginModule, error) {
	var m model.PluginModule
	if err := r.db.Where("`key` = ?", key).First(&m).Error; err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *PluginRepo) Create(m *model.PluginModule) error { return r.db.Create(m).Error }

func (r *PluginRepo) Save(m *model.PluginModule) error { return r.db.Save(m).Error }

func (r *PluginRepo) Updates(id uint64, fields map[string]interface{}) error {
	return r.db.Model(&model.PluginModule{}).Where("id = ?", id).Updates(fields).Error
}

func (r *PluginRepo) Count() (int64, error) {
	var n int64
	err := r.db.Model(&model.PluginModule{}).Count(&n).Error
	return n, err
}

// ===== 门店预约与排班（插件 booking） =====

// BookingRepo 排班与预约数据访问
type BookingRepo struct{ db *gorm.DB }

// BookingShiftFilter 排班查询条件
type BookingShiftFilter struct {
	StoreID  uint64
	Date     string
	DateFrom string
	DateTo   string
	Status   *int8
	Page     int
	PageSize int
}

// BookingOrderFilter 预约查询条件
type BookingOrderFilter struct {
	StoreID    uint64
	ShiftID    uint64
	EmployeeID uint64
	Status     string
	DateFrom   string
	DateTo     string
	Keyword    string
	Page       int
	PageSize   int
}

func (r *BookingRepo) DB() *gorm.DB { return r.db }

// Shifts 排班列表（后台）
func (r *BookingRepo) Shifts(f BookingShiftFilter) ([]model.BookingShift, int64, error) {
	q := r.db.Model(&model.BookingShift{})
	if f.StoreID > 0 {
		q = q.Where("store_id = ?", f.StoreID)
	}
	if f.Date != "" {
		q = q.Where("shift_date = ?", f.Date)
	}
	if f.DateFrom != "" {
		q = q.Where("shift_date >= ?", f.DateFrom)
	}
	if f.DateTo != "" {
		q = q.Where("shift_date <= ?", f.DateTo)
	}
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.BookingShift
	err := q.Order("shift_date ASC, start_time ASC, id ASC").
		Offset((f.Page - 1) * f.PageSize).Limit(f.PageSize).Find(&list).Error
	return list, total, err
}

// ShiftsOnDate 某门店某天的排班（员工端）
func (r *BookingRepo) ShiftsOnDate(storeID uint64, date string) ([]model.BookingShift, error) {
	var list []model.BookingShift
	q := r.db.Where("status = ?", model.StatusEnabled).Where("shift_date = ?", date)
	if storeID > 0 {
		q = q.Where("store_id = ?", storeID)
	}
	err := q.Order("start_time ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *BookingRepo) FindShift(id uint64) (*model.BookingShift, error) {
	var s model.BookingShift
	if err := r.db.First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// FindShiftBySlot 查同门店同日同时段是否已存在
func (r *BookingRepo) FindShiftBySlot(storeID uint64, date, start, end string) (*model.BookingShift, error) {
	var s model.BookingShift
	err := r.db.Where("store_id = ? AND shift_date = ? AND start_time = ? AND end_time = ?", storeID, date, start, end).
		First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *BookingRepo) CreateShift(s *model.BookingShift) error { return r.db.Create(s).Error }

func (r *BookingRepo) SaveShift(s *model.BookingShift) error { return r.db.Save(s).Error }

func (r *BookingRepo) DeleteShift(id uint64) error {
	return r.db.Delete(&model.BookingShift{}, id).Error
}

// ReserveShift 原子占用一个名额；返回 false 表示已满或已停用
func (r *BookingRepo) ReserveShift(id uint64) (bool, error) {
	res := r.db.Model(&model.BookingShift{}).
		Where("id = ? AND status = ? AND (capacity = 0 OR booked < capacity)", id, model.StatusEnabled).
		UpdateColumn("booked", gorm.Expr("booked + 1"))
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

// ReleaseShift 释放一个名额（不会低于 0）
func (r *BookingRepo) ReleaseShift(id uint64) error {
	return r.db.Model(&model.BookingShift{}).Where("id = ? AND booked > 0", id).
		UpdateColumn("booked", gorm.Expr("booked - 1")).Error
}

// Orders 预约列表
func (r *BookingRepo) Orders(f BookingOrderFilter) ([]model.BookingOrder, int64, error) {
	q := r.db.Model(&model.BookingOrder{})
	if f.StoreID > 0 {
		q = q.Where("store_id = ?", f.StoreID)
	}
	if f.ShiftID > 0 {
		q = q.Where("shift_id = ?", f.ShiftID)
	}
	if f.EmployeeID > 0 {
		q = q.Where("employee_id = ?", f.EmployeeID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.DateFrom != "" {
		q = q.Where("shift_date >= ?", f.DateFrom)
	}
	if f.DateTo != "" {
		q = q.Where("shift_date <= ?", f.DateTo)
	}
	if kw := strings.TrimSpace(f.Keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("code LIKE ? OR employee_name LIKE ? OR employee_no LIKE ? OR mobile LIKE ? OR store_name LIKE ?", like, like, like, like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.BookingOrder
	err := q.Order("shift_date DESC, start_time DESC, id DESC").
		Offset((f.Page - 1) * f.PageSize).Limit(f.PageSize).Find(&list).Error
	return list, total, err
}

func (r *BookingRepo) FindOrder(id uint64) (*model.BookingOrder, error) {
	var o model.BookingOrder
	if err := r.db.First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *BookingRepo) CreateOrder(o *model.BookingOrder) error { return r.db.Create(o).Error }

func (r *BookingRepo) SaveOrder(o *model.BookingOrder) error { return r.db.Save(o).Error }

// ActiveOrder 同一时段同一人的有效预约（未取消、未完成）
func (r *BookingRepo) ActiveOrder(shiftID, employeeID uint64) (*model.BookingOrder, error) {
	var o model.BookingOrder
	err := r.db.Where("shift_id = ? AND employee_id = ? AND status IN ?", shiftID, employeeID,
		[]string{model.BookingStatusBooked, model.BookingStatusConfirmed}).First(&o).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// CountActiveOrders 时段下未取消的预约数
func (r *BookingRepo) CountActiveOrders(shiftID uint64) (int64, error) {
	var n int64
	err := r.db.Model(&model.BookingOrder{}).Where("shift_id = ? AND status <> ?", shiftID, model.BookingStatusCanceled).
		Count(&n).Error
	return n, err
}

// BookingStats 预约统计
type BookingStats struct {
	Today    int64 `json:"today"`
	Pending  int64 `json:"pending"`
	Week     int64 `json:"week"`
	Canceled int64 `json:"canceled"`
	Total    int64 `json:"total"`
}

// Stats 汇总统计
func (r *BookingRepo) Stats(today, weekEnd string) (BookingStats, error) {
	var st BookingStats
	db := r.db.Model(&model.BookingOrder{})
	if err := db.Where("shift_date = ?", today).Count(&st.Today).Error; err != nil {
		return st, err
	}
	if err := r.db.Model(&model.BookingOrder{}).Where("status = ?", model.BookingStatusBooked).Count(&st.Pending).Error; err != nil {
		return st, err
	}
	if err := r.db.Model(&model.BookingOrder{}).
		Where("shift_date >= ? AND shift_date <= ?", today, weekEnd).Count(&st.Week).Error; err != nil {
		return st, err
	}
	if err := r.db.Model(&model.BookingOrder{}).Where("status = ?", model.BookingStatusCanceled).Count(&st.Canceled).Error; err != nil {
		return st, err
	}
	if err := r.db.Model(&model.BookingOrder{}).Count(&st.Total).Error; err != nil {
		return st, err
	}
	return st, nil
}
