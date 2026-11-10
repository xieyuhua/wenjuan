package repository

import (
	"formcenter/internal/model"
	"gorm.io/gorm"
)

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
