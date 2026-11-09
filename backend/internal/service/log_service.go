package service

import (
	"formcenter/internal/model"
	"formcenter/internal/repository"
)

// LogService 操作日志查询
type LogService struct {
	repo *repository.LogRepo
}

func NewLogService(repo *repository.LogRepo) *LogService { return &LogService{repo: repo} }

func (s *LogService) List(keyword, module string, page, pageSize int) ([]model.OperationLog, int64, error) {
	list, total, err := s.repo.List(keyword, module, page, pageSize)
	if list == nil {
		list = []model.OperationLog{}
	}
	return list, total, err
}
