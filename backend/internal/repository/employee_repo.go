package repository

import (
	"strings"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

type EmployeeRepo struct{ db *gorm.DB }

type EmployeeFilter struct {
	Keyword      string
	IDs          []uint64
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
	if len(f.IDs) > 0 {
		q = q.Where("id IN ?", f.IDs)
	}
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
