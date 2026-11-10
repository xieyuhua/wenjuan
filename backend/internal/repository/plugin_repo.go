package repository

import (
	"formcenter/internal/model"
	"gorm.io/gorm"
)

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
