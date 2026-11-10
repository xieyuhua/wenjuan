package database

import (
	"gorm.io/gorm"
)

// Seed 空库时写入演示数据（部门 / 员工 / 门店 / 表单 / 提交记录）。
func Seed(db *gorm.DB) error {
	if err := seedDepts(db); err != nil {
		return err
	}
	if err := seedEmployees(db); err != nil {
		return err
	}
	if err := seedStores(db); err != nil {
		return err
	}
	if err := seedForms(db); err != nil {
		return err
	}
	if err := seedSubmissions(db); err != nil {
		return err
	}
	if err := seedPlugins(db); err != nil {
		return err
	}
	if err := seedBooking(db); err != nil {
		return err
	}
	if err := seedWorkbench(db); err != nil {
		return err
	}
	return nil
}

func countOf(db *gorm.DB, m interface{}) int64 {
	var n int64
	_ = db.Model(m).Count(&n).Error
	return n
}
