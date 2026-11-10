package dto

import "formcenter/internal/pkg/pagination"

type LogQuery struct {
	Keyword string `form:"keyword"`
	Module  string `form:"module"`
	pagination.Query
}
