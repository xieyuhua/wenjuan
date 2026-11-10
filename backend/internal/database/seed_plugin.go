package database

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sort"
	"strconv"
	"strings"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

// 内置模块的管理端菜单（左侧二级菜单）
// 表单中心自带「装修设置」——待办表单页的标题 / Banner / 公告 / 卡片样式属于表单中心，
// 与平台级「工作台装修」（站点名称 / Logo / 主题色 / 页脚）分开管理。
const formModuleMenus = `[{"path":"/admin/dashboard","title":"概览","icon":"DataBoard","sort":1},` +
	`{"path":"/admin/forms","title":"表单管理","icon":"Document","sort":2},` +
	`{"path":"/admin/submissions","title":"提交记录","icon":"Tickets","sort":3},` +
	`{"path":"/admin/appearance/form","title":"装修设置","icon":"Brush","sort":4}]`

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
		// 老库升级：给表单中心补上「装修设置」菜单（表单中心的装修独立于工作台装修）
		if err := ensureFormAppearanceMenu(db); err != nil {
			return err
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

// ensureFormAppearanceMenu 给已有的表单中心模块补上「装修设置」菜单项。
// 只在缺失时追加，并顺手按 sort 归一化顺序；不删除、不重命名后台自己加的其它菜单。
func ensureFormAppearanceMenu(db *gorm.DB) error {
	var m model.PluginModule
	if err := db.Where("`key` = ?", model.PluginKeyForm).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return fmt.Errorf("读取表单中心模块失败: %w", err)
	}
	items := []map[string]interface{}{}
	if strings.TrimSpace(m.Menus) != "" {
		if err := json.Unmarshal([]byte(m.Menus), &items); err != nil {
			items = []map[string]interface{}{}
		}
	}
	if !strings.Contains(m.Menus, "/admin/appearance/form") {
		items = append(items, map[string]interface{}{
			"path": "/admin/appearance/form", "title": "装修设置", "icon": "Brush", "sort": 4,
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		return menuSort(items[i]["sort"]) < menuSort(items[j]["sort"])
	})
	buf, err := json.Marshal(items)
	if err != nil {
		return fmt.Errorf("生成表单中心菜单失败: %w", err)
	}
	if string(buf) == m.Menus {
		return nil
	}
	if err := db.Model(&model.PluginModule{}).Where("id = ?", m.ID).Update("menus", string(buf)).Error; err != nil {
		return fmt.Errorf("补齐表单中心装修菜单失败: %w", err)
	}
	return nil
}

// menuSort 菜单排序值可能是 int / float64 / string（后台编辑过的历史数据），统一成 float64
func menuSort(v interface{}) float64 {
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	case json.Number:
		f, _ := n.Float64()
		return f
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return f
	}
	return 0
}
