package database

import (
	"fmt"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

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
