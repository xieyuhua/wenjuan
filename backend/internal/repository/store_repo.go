package repository

import (
	"strings"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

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
	// 超出上限收敛到上限（而不是回落到 20，否则调用方传 200 只能拿到 20 家店）
	if limit <= 0 {
		limit = 20
	}
	if limit > 500 {
		limit = 500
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
