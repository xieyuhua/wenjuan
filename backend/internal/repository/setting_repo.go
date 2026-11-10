package repository

import (
	"formcenter/internal/model"
	"gorm.io/gorm"
)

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
