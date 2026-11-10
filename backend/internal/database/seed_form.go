package database

import (
	"fmt"
	"time"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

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
