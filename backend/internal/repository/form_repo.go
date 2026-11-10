package repository

import (
	"strings"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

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
