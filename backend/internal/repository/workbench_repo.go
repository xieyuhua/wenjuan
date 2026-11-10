package repository

import (
	"strings"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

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
