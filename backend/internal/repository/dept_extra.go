package repository

import (
	gorm "gorm.io/gorm"

	"formcenter/internal/model"
)

// FindByIDs 按 ID 批量查询部门。
func (r *DeptRepo) FindByIDs(ids []uint64) ([]model.Department, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var list []model.Department
	err := r.db.Where("id IN ?", ids).Find(&list).Error
	return list, err
}

// FindByWeComIDs 按企业微信部门 ID 批量查询。
func (r *DeptRepo) FindByWeComIDs(ids []int64) ([]model.Department, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var list []model.Department
	err := r.db.Where("wecom_dept_id IN ?", ids).Find(&list).Error
	return list, err
}

// Tx 暴露事务入口，供跨仓储的一致性写入使用。
func (r *DeptRepo) Tx(fn func(tx *gorm.DB) error) error { return r.db.Transaction(fn) }
