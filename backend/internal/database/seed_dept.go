package database

import (
	"fmt"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

func seedDepts(db *gorm.DB) error {
	if countOf(db, &model.Department{}) > 0 {
		return nil
	}
	depts := []model.Department{
		{ID: 1, ParentID: 0, Name: "示例企业有限公司", Code: "HQ", Path: "/1/", Level: 1, Sort: 1, Status: 1, WeComDeptID: 1, LeaderName: "总经理"},
		{ID: 2, ParentID: 1, Name: "运营管理中心", Code: "OPS", Path: "/1/2/", Level: 2, Sort: 1, Status: 1, WeComDeptID: 2},
		{ID: 3, ParentID: 1, Name: "华东大区", Code: "EAST", Path: "/1/3/", Level: 2, Sort: 2, Status: 1, WeComDeptID: 3},
		{ID: 4, ParentID: 1, Name: "华南大区", Code: "SOUTH", Path: "/1/4/", Level: 2, Sort: 3, Status: 1, WeComDeptID: 4},
		{ID: 5, ParentID: 3, Name: "上海一部", Code: "SH1", Path: "/1/3/5/", Level: 3, Sort: 1, Status: 1, WeComDeptID: 5},
		{ID: 6, ParentID: 3, Name: "上海二部", Code: "SH2", Path: "/1/3/6/", Level: 3, Sort: 2, Status: 1, WeComDeptID: 6},
		{ID: 7, ParentID: 3, Name: "杭州分部", Code: "HZ", Path: "/1/3/7/", Level: 3, Sort: 3, Status: 1, WeComDeptID: 7},
		{ID: 8, ParentID: 4, Name: "广州分部", Code: "GZ", Path: "/1/4/8/", Level: 3, Sort: 1, Status: 1, WeComDeptID: 8},
		{ID: 9, ParentID: 4, Name: "深圳分部", Code: "SZ", Path: "/1/4/9/", Level: 3, Sort: 2, Status: 1, WeComDeptID: 9},
		{ID: 10, ParentID: 2, Name: "信息技术部", Code: "IT", Path: "/1/2/10/", Level: 3, Sort: 1, Status: 1, WeComDeptID: 10},
	}
	if err := db.Create(&depts).Error; err != nil {
		return fmt.Errorf("初始化部门失败: %w", err)
	}
	// 企业编码（企业特定标识）：同一编码空间内 区域编码 唯一，门店通过区域编码关联
	if err := db.Model(&model.Department{}).Where("enterprise_code = '' OR enterprise_code IS NULL").
		Update("enterprise_code", "DEMO").Error; err != nil {
		return fmt.Errorf("初始化部门企业编码失败: %w", err)
	}
	return nil
}
