package database

import (
	"fmt"
	"log"
	"time"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"formcenter/internal/model"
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

// 内置模块的管理端菜单（左侧二级菜单）
const formModuleMenus = `[{"path":"/admin/dashboard","title":"概览","icon":"DataBoard","sort":1},` +
	`{"path":"/admin/forms","title":"表单管理","icon":"Document","sort":2},` +
	`{"path":"/admin/submissions","title":"提交记录","icon":"Tickets","sort":3}]`

// 门店预约与排班模块的管理端菜单
const bookingModuleMenus = `[{"path":"/admin/booking/shifts","title":"排班管理","icon":"Calendar","sort":1},` +
	`{"path":"/admin/booking/orders","title":"预约记录","icon":"Tickets","sort":2}]`

// seedPlugins 内置插件模块：表单中心（表单设计 / 待办表单 / 我的记录 / 核销台）+ 门店预约与排班。
// 后续新增需求 = 再加一个模块记录（含管理端菜单）+ 对应页面地址，不需要改动已有模块。
func seedPlugins(db *gorm.DB) error {
	if countOf(db, &model.PluginModule{}) > 0 {
		// 老库升级：补齐内置模块的管理端菜单（为空才补，不覆盖后台改过的配置）
		builtinMenus := []struct {
			key   string
			menus string
			sort  int
		}{
			{model.PluginKeyForm, formModuleMenus, 1},
			{model.PluginKeyBooking, bookingModuleMenus, 2},
		}
		for _, b := range builtinMenus {
			if err := db.Model(&model.PluginModule{}).
				Where("`key` = ? AND (menus IS NULL OR menus = '' OR menus = '[]')", b.key).
				Update("menus", b.menus).Error; err != nil {
				return fmt.Errorf("补齐插件模块菜单失败: %w", err)
			}
			// 排序为 0 的老数据给个默认序号，保证导航顺序稳定
			if err := db.Model(&model.PluginModule{}).
				Where("`key` = ? AND (sort IS NULL OR sort = 0)", b.key).
				Update("sort", b.sort).Error; err != nil {
				return fmt.Errorf("修正插件模块排序失败: %w", err)
			}
		}
		// 老库升级：新增的「门店预约与排班」模块（已存在则跳过）
		var n int64
		if err := db.Model(&model.PluginModule{}).Where("`key` = ?", model.PluginKeyBooking).Count(&n).Error; err != nil {
			return fmt.Errorf("检查插件模块失败: %w", err)
		}
		if n == 0 {
			mod := model.PluginModule{
				Key: model.PluginKeyBooking, Name: "门店预约", Icon: "📅",
				Description: "门店排班、时段预约与到店核销",
				Version:     "1.0.0", Sort: 2, Status: model.StatusEnabled,
				ScopeType: model.PluginScopeAll, Menus: bookingModuleMenus, Builtin: true,
			}
			if err := db.Create(&mod).Error; err != nil {
				return fmt.Errorf("初始化门店预约模块失败: %w", err)
			}
		}
		return nil
	}
	modules := []model.PluginModule{
		{
			Key: model.PluginKeyForm, Name: "表单中心", Icon: "📝",
			Description: "表单设计、待办表单、我的记录、核销台与导出",
			Version:     "1.0.0", Sort: 1, Status: model.StatusEnabled,
			ScopeType: model.PluginScopeAll, Menus: formModuleMenus, Builtin: true,
		},
		{
			Key: model.PluginKeyBooking, Name: "门店预约", Icon: "📅",
			Description: "门店排班、时段预约与到店核销",
			Version:     "1.0.0", Sort: 2, Status: model.StatusEnabled,
			ScopeType: model.PluginScopeAll, Menus: bookingModuleMenus, Builtin: true,
		},
	}
	if err := db.Create(&modules).Error; err != nil {
		return fmt.Errorf("初始化插件模块失败: %w", err)
	}
	log.Printf("[seed] 已写入插件模块：%d 个", len(modules))
	return nil
}

func countOf(db *gorm.DB, m interface{}) int64 {
	var n int64
	_ = db.Model(m).Count(&n).Error
	return n
}

// seedBooking 门店预约演示数据：给 3 家门店生成未来 7 天、每天 3 个时段，并放 1 条演示预约。
func seedBooking(db *gorm.DB) error {
	if countOf(db, &model.BookingShift{}) > 0 {
		return nil
	}
	codes := []string{"SH001", "SH002", "GZ001"}
	slots := []struct {
		Start, End string
		Capacity   int
	}{
		{"09:00", "10:00", 6},
		{"10:30", "11:30", 6},
		{"14:00", "15:00", 4},
	}
	now := time.Now()
	shifts := make([]model.BookingShift, 0, len(codes)*7*len(slots))
	for _, code := range codes {
		var st model.Store
		if err := db.Where("code = ?", code).First(&st).Error; err != nil {
			continue
		}
		for d := 0; d < 7; d++ {
			date := now.AddDate(0, 0, d).Format("2006-01-02")
			for _, sl := range slots {
				shifts = append(shifts, model.BookingShift{
					StoreID: st.ID, StoreCode: st.Code, StoreName: st.Name,
					ShiftDate: date, StartTime: sl.Start, EndTime: sl.End,
					Capacity: sl.Capacity, Status: model.StatusEnabled,
					Remark: "演示排班",
				})
			}
		}
	}
	if len(shifts) == 0 {
		return nil
	}
	if err := db.Create(&shifts).Error; err != nil {
		return fmt.Errorf("初始化门店排班失败: %w", err)
	}

	// 演示预约：张三预约明天上海南京东路店 09:00-10:00
	var emp model.Employee
	if err := db.Where("employee_no = ?", "E1001").First(&emp).Error; err == nil {
		var sh model.BookingShift
		tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")
		if err := db.Where("store_code = ? AND shift_date = ? AND start_time = ?", "SH001", tomorrow, "09:00").
			First(&sh).Error; err == nil {
			code := fmt.Sprintf("YY%s30001", now.Format("060102"))
			order := model.BookingOrder{
				Code: code, ShiftID: sh.ID, StoreID: sh.StoreID, StoreCode: sh.StoreCode, StoreName: sh.StoreName,
				ShiftDate: sh.ShiftDate, StartTime: sh.StartTime, EndTime: sh.EndTime,
				EmployeeID: emp.ID, EmployeeName: emp.Name, EmployeeNo: emp.EmployeeNo, Mobile: emp.Mobile,
				Status: model.BookingStatusBooked, Remark: "演示预约：到店办理业务",
			}
			if err := db.Create(&order).Error; err == nil {
				_ = db.Model(&model.BookingShift{}).Where("id = ?", sh.ID).
					UpdateColumn("booked", gorm.Expr("booked + 1")).Error
			}
		}
	}
	log.Printf("[seed] 已写入门店排班：%d 个时段", len(shifts))
	return nil
}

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

func seedStores(db *gorm.DB) error {
	if countOf(db, &model.Store{}) > 0 {
		return nil
	}
	stores := []model.Store{
		{Code: "SH001", Name: "上海南京东路店", ShortName: "南京东路店", Region: "华东", Province: "上海", City: "上海", District: "黄浦区", Address: "南京东路 300 号", Manager: "张三", Phone: "021-60000001", DeptID: 5, DeptName: "上海一部", Status: 1, Sort: 1},
		{Code: "SH002", Name: "上海徐家汇店", ShortName: "徐家汇店", Region: "华东", Province: "上海", City: "上海", District: "徐汇区", Address: "漕溪北路 88 号", Manager: "张三", Phone: "021-60000002", DeptID: 5, DeptName: "上海一部", Status: 1, Sort: 2},
		{Code: "SH003", Name: "上海陆家嘴店", ShortName: "陆家嘴店", Region: "华东", Province: "上海", City: "上海", District: "浦东新区", Address: "世纪大道 1 号", Manager: "李娜", Phone: "021-60000003", DeptID: 6, DeptName: "上海二部", Status: 1, Sort: 3},
		{Code: "HZ001", Name: "杭州西湖店", ShortName: "西湖店", Region: "华东", Province: "浙江", City: "杭州", District: "西湖区", Address: "延安路 200 号", Manager: "李四", Phone: "0571-80000001", DeptID: 7, DeptName: "杭州分部", Status: 1, Sort: 4},
		{Code: "HZ002", Name: "杭州钱江新城店", ShortName: "钱江新城店", Region: "华东", Province: "浙江", City: "杭州", District: "上城区", Address: "富春路 100 号", Manager: "李四", Phone: "0571-80000002", DeptID: 7, DeptName: "杭州分部", Status: 1, Sort: 5},
		{Code: "GZ001", Name: "广州天河城店", ShortName: "天河城店", Region: "华南", Province: "广东", City: "广州", District: "天河区", Address: "天河路 208 号", Manager: "王五", Phone: "020-70000001", DeptID: 8, DeptName: "广州分部", Status: 1, Sort: 6},
		{Code: "GZ002", Name: "广州白云万达店", ShortName: "白云万达店", Region: "华南", Province: "广东", City: "广州", District: "白云区", Address: "云城东路 501 号", Manager: "王五", Phone: "020-70000002", DeptID: 8, DeptName: "广州分部", Status: 1, Sort: 7},
		{Code: "SZ001", Name: "深圳福田中心店", ShortName: "福田中心店", Region: "华南", Province: "广东", City: "深圳", District: "福田区", Address: "福华三路 88 号", Manager: "陈静", Phone: "0755-90000001", DeptID: 9, DeptName: "深圳分部", Status: 1, Sort: 8},
		{Code: "SZ002", Name: "深圳南山海岸城店", ShortName: "海岸城店", Region: "华南", Province: "广东", City: "深圳", District: "南山区", Address: "文心五路 33 号", Manager: "陈静", Phone: "0755-90000002", DeptID: 9, DeptName: "深圳分部", Status: 1, Sort: 9},
	}
	if err := db.Create(&stores).Error; err != nil {
		return fmt.Errorf("初始化门店失败: %w", err)
	}
	// 门店：企业编码 + 区域编码（与组织架构的区域编码 SH1/SH2/HZ/GZ/SZ 关联）
	areaByDept := map[uint64]string{5: "SH1", 6: "SH2", 7: "HZ", 8: "GZ", 9: "SZ", 3: "EAST", 4: "SOUTH"}
	for _, st := range stores {
		area := areaByDept[st.DeptID]
		if err := db.Model(&model.Store{}).Where("id = ?", st.ID).Updates(map[string]interface{}{
			"enterprise_code": "DEMO", "area_code": area,
		}).Error; err != nil {
			return fmt.Errorf("初始化门店关联编码失败: %w", err)
		}
	}
	// 按门店编码回填 门店人员 关联（人员.门店编码 → 门店）
	var emps []model.Employee
	if err := db.Where("store_code <> ''").Find(&emps).Error; err == nil {
		for _, e := range emps {
			var st model.Store
			if err := db.Where("enterprise_code = ? AND code = ?", e.EnterpriseCode, e.StoreCode).First(&st).Error; err != nil {
				continue
			}
			_ = db.Model(&model.Employee{}).Where("id = ?", e.ID).Updates(map[string]interface{}{
				"store_id": st.ID, "store_name": st.Name,
			}).Error
		}
	}
	return nil
}

func seedForms(db *gorm.DB) error {
	if countOf(db, &model.Form{}) > 0 {
		return nil
	}

	verifyFields := []model.FormField{
		{Key: "store", Label: "所属门店", Type: "store", Required: true, Placeholder: "搜索门店名称 / 编码", Width: "full", ShowInList: true},
		{Key: "material", Label: "物料名称", Type: "text", Required: true, Placeholder: "如：宣传立牌", Width: "half", ShowInList: true},
		{Key: "quantity", Label: "数量", Type: "number", Required: true, Rules: model.FieldRules{Min: floatPtr(1), Max: floatPtr(99999)}, Width: "half", ShowInList: true},
		{Key: "unit", Label: "单位", Type: "select", Required: true, Width: "half", ShowInList: true,
			Options: []model.FieldOption{{Label: "件", Value: "件"}, {Label: "箱", Value: "箱"}, {Label: "包", Value: "包"}, {Label: "套", Value: "套"}}},
		{Key: "receiver", Label: "领取人", Type: "text", Required: true, Width: "half", ShowInList: true},
		{Key: "receive_date", Label: "领取日期", Type: "date", Required: true, Width: "half", ShowInList: true},
		{Key: "photos", Label: "现场照片", Type: "image", Required: false, Width: "full", Rules: model.FieldRules{MaxCount: 3}},
		{Key: "remark", Label: "备注说明", Type: "textarea", Required: false, Placeholder: "补充说明（选填）", Width: "full"},
	}

	collectFields := []model.FormField{
		{Key: "store", Label: "巡检门店", Type: "store", Required: true, Placeholder: "搜索门店", Width: "full", ShowInList: true},
		{Key: "inspect_date", Label: "巡检日期", Type: "date", Required: true, Width: "half", ShowInList: true},
		{Key: "inspector", Label: "巡检人", Type: "text", Required: true, Width: "half", ShowInList: true},
		{Key: "score", Label: "门店评分", Type: "rate", Required: true, Rules: model.FieldRules{Min: floatPtr(1), Max: floatPtr(5)}, Width: "full", ShowInList: true},
		{Key: "issues", Label: "问题类型", Type: "multi_select", Required: false, Width: "full", ShowInList: true,
			Options: []model.FieldOption{
				{Label: "陈列不规范", Value: "陈列不规范"}, {Label: "卫生不达标", Value: "卫生不达标"},
				{Label: "服务态度", Value: "服务态度"}, {Label: "库存异常", Value: "库存异常"}, {Label: "安全隐患", Value: "安全隐患"},
			}},
		{Key: "detail", Label: "问题描述", Type: "textarea", Required: false, Placeholder: "请描述发现的问题", Width: "full"},
		{Key: "photos", Label: "现场照片", Type: "image", Required: false, Width: "full", Rules: model.FieldRules{MaxCount: 6}},
	}

	trainFields := []model.FormField{
		{Key: "course", Label: "培训场次", Type: "select", Required: true, Width: "full", ShowInList: true,
			Options: []model.FieldOption{
				{Label: "11月门店运营集训（11-15）", Value: "2026-11-15 门店运营集训"},
				{Label: "11月新品知识培训（11-22）", Value: "2026-11-22 新品知识培训"},
				{Label: "12月服务礼仪培训（12-06）", Value: "2026-12-06 服务礼仪培训"},
			}},
		{Key: "store", Label: "所属门店", Type: "store", Required: true, Width: "full", ShowInList: true},
		{Key: "need_lunch", Label: "是否需要午餐", Type: "switch", Required: false, Width: "half"},
		{Key: "remark", Label: "备注", Type: "textarea", Required: false, Width: "full"},
	}

	forms := make([]model.Form, 0, 3)
	for i, item := range []struct {
		Title    string
		Subtitle string
		Type     string
		Desc     string
		Icon     string
		IconBg   string
		Badge    string
		Fields   []model.FormField
	}{
		{"门店物料登记核销表", "物料领取登记，后台核销后生效", model.FormTypeVerify,
			"请在领取物料后如实登记，运营中心将在 1 个工作日内核销。", "📦", "#e8f1ff", "需核销", verifyFields},
		{"门店巡检信息收集表", "每周巡检拍照上传，问题闭环跟踪", model.FormTypeCollect,
			"请如实填写巡检结果并上传现场照片。", "🔍", "#e9f9ef", "每周", collectFields},
		{"员工培训报名表", "门店培训报名，名额有限", model.FormTypeCollect,
			"请选择要参加的培训场次，报名后留意企业微信通知。", "🎓", "#fff4e6", "", trainFields},
	} {
		fieldsJSON, err := model.EncodeJSON(item.Fields)
		if err != nil {
			return err
		}
		scopeJSON, err := model.EncodeJSON([]uint64{})
		if err != nil {
			return err
		}
		status := model.StatusEnabled
		f := model.Form{
			Code:          fmt.Sprintf("DEMO%s%02d", time.Now().Format("060102"), i+1),
			Title:         item.Title,
			Subtitle:      item.Subtitle,
			Type:          item.Type,
			Description:   item.Desc,
			IconBg:        item.IconBg,
			Badge:         item.Badge,
			CardStyle:     "card",
			Fields:        fieldsJSON,
			Status:        status,
			NeedVerify:    item.Type == model.FormTypeVerify,
			AllowMultiple: item.Type != model.FormTypeVerify,
			AllowSelfView: true,
			AllowExport:   true,
			RequireStore:  true,
			ScopeDeptIDs:  scopeJSON,
			Sort:          i + 1,
			CreatedBy:     1,
			CreatorName:   "系统管理员",
		}
		forms = append(forms, f)
	}
	if err := db.Create(&forms).Error; err != nil {
		return fmt.Errorf("初始化表单失败: %w", err)
	}
	return nil
}

func seedSubmissions(db *gorm.DB) error {
	if countOf(db, &model.FormSubmission{}) > 0 {
		return nil
	}
	var forms []model.Form
	if err := db.Order("id ASC").Find(&forms).Error; err != nil {
		return err
	}
	if len(forms) < 2 {
		return nil
	}

	type empInfo struct {
		ID       uint64
		Name     string
		No       string
		Mobile   string
		DeptL1   string
		DeptL2   string
		DeptL3   string
		DeptPath string
		DeptID   uint64
	}
	emps := []empInfo{
		{3, "张三", "E1001", "13800000001", "示例企业有限公司", "华东大区", "上海一部", "/1/3/5/", 5},
		{4, "李四", "E1002", "13800000002", "示例企业有限公司", "华东大区", "杭州分部", "/1/3/7/", 7},
		{5, "王五", "E1003", "13800000003", "示例企业有限公司", "华南大区", "广州分部", "/1/4/8/", 8},
	}

	stores := []struct {
		ID   uint64
		Name string
	}{
		{1, "上海南京东路店"}, {2, "上海徐家汇店"}, {4, "杭州西湖店"}, {6, "广州天河城店"},
	}

	now := time.Now()
	subs := make([]model.FormSubmission, 0, 8)
	for i := 0; i < 8; i++ {
		f := forms[i%2]
		emp := emps[i%len(emps)]
		st := stores[i%len(stores)]
		data := map[string]interface{}{}
		if f.Type == model.FormTypeVerify {
			data = map[string]interface{}{
				"store": st.Name, "material": []string{"宣传立牌", "试用装", "收银纸", "陈列架"}[i%4],
				"quantity": float64([]int{2, 5, 10, 1}[i%4]), "unit": []string{"件", "箱", "包", "套"}[i%4],
				"receiver": emp.Name, "receive_date": now.AddDate(0, 0, -i).Format("2006-01-02"),
				"remark": "门店活动现场使用",
			}
		} else {
			data = map[string]interface{}{
				"store": st.Name, "inspect_date": now.AddDate(0, 0, -i).Format("2006-01-02"),
				"inspector": emp.Name, "score": float64(3 + i%3),
				"issues": []string{"陈列不规范", "卫生不达标"},
				"detail": "入口陈列未按标准摆放，已现场提醒整改。",
			}
		}
		dataJSON, err := model.EncodeJSON(data)
		if err != nil {
			return err
		}
		verifyStatus := model.VerifyStatusNone
		status := model.SubmissionStatusSubmitted
		if f.Type == model.FormTypeVerify {
			verifyStatus = model.VerifyStatusPending
			if i%2 == 0 {
				verifyStatus = model.VerifyStatusPassed
				status = model.SubmissionStatusVerified
			}
		}
		sub := model.FormSubmission{
			FormID: f.ID, FormTitle: f.Title, FormType: f.Type,
			EmployeeID: emp.ID, EmployeeName: emp.Name, EmployeeNo: emp.No, Mobile: emp.Mobile,
			DeptID: emp.DeptID, DeptPath: emp.DeptPath,
			DeptNames: emp.DeptL1 + "/" + emp.DeptL2 + "/" + emp.DeptL3, DeptLevel: 3,
			DeptL1: emp.DeptL1, DeptL2: emp.DeptL2, DeptL3: emp.DeptL3,
			StoreID: st.ID, StoreName: st.Name,
			Data: dataJSON, Status: status, VerifyStatus: verifyStatus,
			Source: "wecom", CreatedAt: now.AddDate(0, 0, -i).Add(time.Duration(i) * time.Hour),
		}
		if verifyStatus == model.VerifyStatusPassed {
			t := now.AddDate(0, 0, -i).Add(3 * time.Hour)
			sub.VerifyAt = &t
			sub.VerifyByID = 1
			sub.VerifyByName = "系统管理员"
			sub.VerifyRemark = "已核对物料出库单"
			sub.VerifyCode = fmt.Sprintf("HX%s%04d", t.Format("060102"), 1000+i)
		} else if f.Type == model.FormTypeVerify {
			sub.VerifyCode = fmt.Sprintf("HX%s%04d", now.Format("060102"), 2000+i)
		}
		subs = append(subs, sub)
	}
	// 追加 2 条同部门待核销记录（张三 / 孙七），便于演示核销台与「同事代核销」
	var verifyForm *model.Form
	for i := range forms {
		if forms[i].Type == model.FormTypeVerify {
			verifyForm = &forms[i]
			break
		}
	}
	if verifyForm != nil {
		extras := []struct {
			emp      empInfo
			material string
			qty      int
			day      int
		}{
			{empInfo{3, "张三", "E1001", "13800000001", "示例企业有限公司", "华东大区", "上海一部", "/1/3/5/", 5}, "宣传立牌", 6, 1},
			{empInfo{7, "孙七", "E1005", "13800000005", "示例企业有限公司", "华东大区", "上海一部", "/1/3/5/", 5}, "试用装", 12, 2},
		}
		for k, ex := range extras {
			data, err := model.EncodeJSON(map[string]interface{}{
				"store": "上海南京东路店", "material": ex.material, "quantity": float64(ex.qty),
				"unit": "件", "receiver": ex.emp.Name,
				"receive_date": now.AddDate(0, 0, -ex.day).Format("2006-01-02"),
				"remark":       "演示待核销记录",
			})
			if err != nil {
				return err
			}
			subs = append(subs, model.FormSubmission{
				FormID: verifyForm.ID, FormTitle: verifyForm.Title, FormType: verifyForm.Type,
				EmployeeID: ex.emp.ID, EmployeeName: ex.emp.Name, EmployeeNo: ex.emp.No, Mobile: ex.emp.Mobile,
				DeptID: ex.emp.DeptID, DeptPath: ex.emp.DeptPath,
				DeptNames: ex.emp.DeptL1 + "/" + ex.emp.DeptL2 + "/" + ex.emp.DeptL3, DeptLevel: 3,
				DeptL1: ex.emp.DeptL1, DeptL2: ex.emp.DeptL2, DeptL3: ex.emp.DeptL3,
				StoreID: 1, StoreName: "上海南京东路店",
				Data: data, Status: model.SubmissionStatusSubmitted, VerifyStatus: model.VerifyStatusPending,
				VerifyCode: fmt.Sprintf("HX%s%04d", now.Format("060102"), 3000+k),
				Source:     "wecom",
				CreatedAt:  now.AddDate(0, 0, -ex.day).Add(time.Duration(k) * time.Minute),
			})
		}
		// 追加 1 条已作废记录，便于演示「作废」的标识与留痕
		if data, err := model.EncodeJSON(map[string]interface{}{
			"store": "上海南京东路店", "material": "宣传立牌", "quantity": float64(3),
			"unit": "件", "receiver": "张三",
			"receive_date": now.AddDate(0, 0, -3).Format("2006-01-02"),
			"remark":       "重复登记",
		}); err == nil {
			cancelAt := now.AddDate(0, 0, -3).Add(90 * time.Minute)
			subs = append(subs, model.FormSubmission{
				FormID: verifyForm.ID, FormTitle: verifyForm.Title, FormType: verifyForm.Type,
				EmployeeID: 3, EmployeeName: "张三", EmployeeNo: "E1001", Mobile: "13800000001",
				DeptID: 5, DeptPath: "/1/3/5/",
				DeptNames: "示例企业有限公司/华东大区/上海一部", DeptLevel: 3,
				DeptL1: "示例企业有限公司", DeptL2: "华东大区", DeptL3: "上海一部",
				StoreID: 1, StoreName: "上海南京东路店",
				Data: data, Status: model.SubmissionStatusCanceled, VerifyStatus: model.VerifyStatusPending,
				VerifyCode:   fmt.Sprintf("HX%s%04d", now.Format("060102"), 3990),
				Source:       "wecom",
				CreatedAt:    now.AddDate(0, 0, -3),
				CancelAt:     &cancelAt,
				CancelByID:   1,
				CancelByName: "系统管理员",
				CancelReason: "重复登记，作废后重新提交",
			})
		}
	}

	if err := db.Create(&subs).Error; err != nil {
		return fmt.Errorf("初始化提交记录失败: %w", err)
	}
	log.Printf("[seed] 已写入演示数据：%d 个部门 / %d 名员工 / %d 家门店 / %d 个表单 / %d 条记录", 10, 7, 9, len(forms), len(subs))
	return nil
}

func floatPtr(f float64) *float64 { return &f }

// seedWorkbench 工作台演示数据：两个分类 + 若干入口（含内部页面与外部系统）。
// 入口地址支持 {userid} 等占位符；打开时还会自动追加授权参数（工号 + 时间戳 + 签名）。
func seedWorkbench(db *gorm.DB) error {
	if countOf(db, &model.WorkbenchCategory{}) > 0 {
		// 老库升级：补齐「门店预约」入口（已存在同名入口则跳过）
		var n int64
		if err := db.Model(&model.WorkbenchApp{}).Where("name = ?", "门店预约").Count(&n).Error; err != nil {
			return fmt.Errorf("检查工作台入口失败: %w", err)
		}
		if n == 0 {
			var cat model.WorkbenchCategory
			if err := db.Order("sort ASC, id ASC").First(&cat).Error; err == nil {
				app := model.WorkbenchApp{
					CategoryID: cat.ID, CategoryName: cat.Name, Name: "门店预约", Icon: "📅", Color: "#ec4899",
					ModuleKey: model.PluginKeyBooking, URL: "/#/booking", OpenType: model.WorkbenchOpenSelf,
					Sort: 9, Status: model.StatusEnabled, Remark: "选择门店与时段预约到店",
				}
				if err := db.Create(&app).Error; err != nil {
					return fmt.Errorf("补齐工作台入口失败: %w", err)
				}
			}
		}
		return nil
	}
	cats := []model.WorkbenchCategory{
		{Name: "常用工具", Icon: "🧰", Sort: 1, Status: model.StatusEnabled, Remark: "日常最常用的入口"},
		{Name: "业务系统", Icon: "🗂", Sort: 2, Status: model.StatusEnabled, Remark: "内部业务系统"},
	}
	if err := db.Create(&cats).Error; err != nil {
		return fmt.Errorf("初始化工作台分类失败: %w", err)
	}

	apps := []model.WorkbenchApp{
		{CategoryID: cats[0].ID, CategoryName: cats[0].Name, Name: "待办表单", Icon: "📝", Color: "#1677ff",
			ModuleKey: model.PluginKeyForm,
			URL:       "/#/forms", OpenType: model.WorkbenchOpenSelf, Sort: 1, Status: model.StatusEnabled, Remark: "我要填写的表单"},
		{CategoryID: cats[0].ID, CategoryName: cats[0].Name, Name: "我的记录", Icon: "🗒", Color: "#16a34a",
			ModuleKey: model.PluginKeyForm,
			URL:       "/#/records", OpenType: model.WorkbenchOpenSelf, Sort: 2, Status: model.StatusEnabled, Remark: "查看我提交的记录"},
		{CategoryID: cats[0].ID, CategoryName: cats[0].Name, Name: "核销台", Icon: "✅", Color: "#f59e0b",
			ModuleKey: model.PluginKeyForm,
			URL:       "/#/verify", OpenType: model.WorkbenchOpenSelf, Sort: 3, Status: model.StatusEnabled, Remark: "输入核销码/姓名/手机号查询核销"},
		{CategoryID: cats[0].ID, CategoryName: cats[0].Name, Name: "企业微信", Icon: "💬", Color: "#07c160",
			URL: "https://work.weixin.qq.com/", OpenType: model.WorkbenchOpenBlank, Sort: 4, Status: model.StatusEnabled, Remark: "外部系统示例"},
		{CategoryID: cats[1].ID, CategoryName: cats[1].Name, Name: "数据看板", Icon: "📊", Color: "#7c3aed",
			URL: "https://example.com/dashboard?from=workbench", OpenType: model.WorkbenchOpenBlank, Sort: 1,
			Status: model.StatusEnabled, Remark: "会追加 userid / sign 等授权参数"},
		{CategoryID: cats[1].ID, CategoryName: cats[1].Name, Name: "门店预约", Icon: "📅", Color: "#ec4899",
			ModuleKey: model.PluginKeyBooking,
			URL:       "/#/booking", OpenType: model.WorkbenchOpenSelf, Sort: 0, Status: model.StatusEnabled, Remark: "选择门店与时段预约到店"},
		{CategoryID: cats[1].ID, CategoryName: cats[1].Name, Name: "OA 审批", Icon: "🧾", Color: "#0ea5e9",
			URL: "https://example.com/oa?sso=1", OpenType: model.WorkbenchOpenBlank, Sort: 2,
			Status: model.StatusEnabled, Remark: "占位示例，可在后台改成真实地址"},
	}
	if err := db.Create(&apps).Error; err != nil {
		return fmt.Errorf("初始化工作台入口失败: %w", err)
	}

	// 演示「可见范围」：数据看板只对「华东大区」（含下级）可见
	var east model.Department
	if err := db.Where("code = ?", "EAST").First(&east).Error; err == nil && east.ID > 0 {
		if err := db.Model(&model.WorkbenchApp{}).Where("name = ?", "数据看板").Updates(map[string]interface{}{
			"scope_type":     model.WorkbenchScopeDept,
			"scope_dept_ids": fmt.Sprintf("%d", east.ID),
			"remark":         "会追加 userid / sign 等授权参数；示例：仅华东大区可见",
		}).Error; err != nil {
			return fmt.Errorf("初始化工作台可见范围失败: %w", err)
		}
	}

	log.Printf("[seed] 已写入工作台：%d 个分类 / %d 个入口", len(cats), len(apps))
	return nil
}
