package repository

import (
	"strings"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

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
