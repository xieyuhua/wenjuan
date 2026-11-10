package database

import (
	"fmt"

	"formcenter/internal/model"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func seedEmployees(db *gorm.DB) error {
	if countOf(db, &model.Employee{}) > 0 {
		return nil
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("123456"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	pwd := string(hash)
	mkWeCom := func(s string) *string { return &s }

	emps := []model.Employee{
		{Username: "admin", Name: "系统管理员", PasswordHash: pwd, EmployeeNo: "A0001", Mobile: "13800000000",
			DeptID: 10, DeptName: "信息技术部", DeptPath: "/1/2/10/", Position: "信息技术部负责人",
			Role: model.RoleSuperAdmin, Status: 1, WeComUserID: mkWeCom("admin")},
		{Username: "manager", Name: "王经理", PasswordHash: pwd, EmployeeNo: "M0001", Mobile: "13800000009",
			DeptID: 3, DeptName: "华东大区", DeptPath: "/1/3/", Position: "华东大区经理",
			EnterpriseCode: "DEMO", PositionCode: model.PositionCodeAreaManager, PositionName: "区域经理",
			Role: model.RoleManager, Status: 1, WeComUserID: mkWeCom("manager")},
		{Username: "zhangsan", Name: "张三", PasswordHash: pwd, EmployeeNo: "E1001", Mobile: "13800000001",
			DeptID: 5, DeptName: "上海一部", DeptPath: "/1/3/5/", Position: "门店店长",
			EnterpriseCode: "DEMO", StoreCode: "SH001", StoreName: "上海南京东路店",
			PositionCode: model.PositionCodeStoreManager, PositionName: "店长",
			Role: model.RoleUser, Status: 1, WeComUserID: mkWeCom("zhangsan")},
		{Username: "lisi", Name: "李四", PasswordHash: pwd, EmployeeNo: "E1002", Mobile: "13800000002",
			DeptID: 7, DeptName: "杭州分部", DeptPath: "/1/3/7/", Position: "区域督导",
			EnterpriseCode: "DEMO",
			Role:           model.RoleUser, Status: 1, WeComUserID: mkWeCom("lisi")},
		{Username: "wangwu", Name: "王五", PasswordHash: pwd, EmployeeNo: "E1003", Mobile: "13800000003",
			DeptID: 8, DeptName: "广州分部", DeptPath: "/1/4/8/", Position: "门店店长",
			EnterpriseCode: "DEMO", StoreCode: "GZ001", StoreName: "广州天河城店",
			PositionCode: model.PositionCodeStoreManager, PositionName: "店长",
			Role: model.RoleUser, Status: 1, WeComUserID: mkWeCom("wangwu")},
		{Username: "ops", Name: "赵运营", PasswordHash: pwd, EmployeeNo: "E1004", Mobile: "13800000004",
			DeptID: 2, DeptName: "运营管理中心", DeptPath: "/1/2/", Position: "运营专员",
			EnterpriseCode: "DEMO",
			Role:           model.RoleUser, Status: 1, WeComUserID: mkWeCom("ops")},
		{Username: "sunqi", Name: "孙七", PasswordHash: pwd, EmployeeNo: "E1005", Mobile: "13800000005",
			DeptID: 5, DeptName: "上海一部", DeptPath: "/1/3/5/", Position: "门店运营专员",
			EnterpriseCode: "DEMO", StoreCode: "SH001", StoreName: "上海南京东路店",
			Role: model.RoleUser, Status: 1, WeComUserID: mkWeCom("sunqi")},
	}
	if err := db.Create(&emps).Error; err != nil {
		return fmt.Errorf("初始化员工失败: %w", err)
	}
	return nil
}
