package repository

import (
	"formcenter/internal/model"
	"gorm.io/gorm"
)

type AttachmentRepo struct{ db *gorm.DB }

func (r *AttachmentRepo) Create(a *model.Attachment) error { return r.db.Create(a).Error }

func (r *AttachmentRepo) FindByID(id uint64) (*model.Attachment, error) {
	var a model.Attachment
	if err := r.db.First(&a, id).Error; err != nil {
		return nil, err
	}
	return &a, nil
}
