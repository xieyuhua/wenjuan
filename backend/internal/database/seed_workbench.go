package database

import (
	"fmt"
	"log"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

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
