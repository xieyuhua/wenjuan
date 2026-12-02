package service

import (
	"fmt"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/repository"
)

// importStores 导入门店（按 企业编码 + 门店编码 upsert，区域编码 → 部门）。
func (s *ImportService) importStores(sd *sheetData, res *dto.ImportResult) dto.ImportSheetResult {
	sr := dto.ImportSheetResult{Sheet: SheetStore, Total: len(sd.rows)}
	depts, err := s.repos.Dept.ListAll()
	if err != nil {
		sr.Failed = len(sd.rows)
		s.fail(res, SheetStore, 0, "", "", "读取组织架构失败："+err.Error())
		return sr
	}
	deptIdx := make(map[string]*model.Department, len(depts))
	for i := range depts {
		deptIdx[deptKey(depts[i].EnterpriseCode, depts[i].Code)] = &depts[i]
	}

	seen := map[string]int{}
	for _, r := range sd.rows {
		ent := r.get(sd.header, "企业编码")
		code := r.get(sd.header, "门店编码")
		name := r.get(sd.header, "门店名称")
		area := r.get(sd.header, "区域编码")
		if code == "" {
			sr.Failed++
			s.fail(res, SheetStore, r.num, "门店编码", "", "门店编码不能为空（门店人员通过门店编码关联）")
			continue
		}
		if name == "" {
			sr.Failed++
			s.fail(res, SheetStore, r.num, "门店名称", code, "门店名称不能为空")
			continue
		}
		if first, ok := seen[deptKey(ent, code)]; ok {
			sr.Failed++
			s.fail(res, SheetStore, r.num, "门店编码", code, fmt.Sprintf("与第 %d 行的门店编码重复", first))
			continue
		}
		seen[deptKey(ent, code)] = r.num

		var deptID uint64
		deptName := ""
		if area != "" {
			if d, ok := deptIdx[deptKey(ent, area)]; ok {
				deptID, deptName = d.ID, d.Name
				res.LinkedStores++
			} else {
				s.fail(res, SheetStore, r.num, "区域编码", area,
					"区域编码在组织架构中不存在，门店已导入但未关联部门")
			}
		} else {
			s.fail(res, SheetStore, r.num, "区域编码", "", "未填写区域编码，门店未关联到组织架构")
		}

		st, err := s.repos.Store.FindByEnterpriseCode(ent, code)
		// 状态留空 = 未指定：新建按启用，更新已有门店时保持原状态
		status, hasStatus := parseStatusOpt(r.get(sd.header, "状态"))
		fields := map[string]interface{}{
			"enterprise_code": ent,
			"name":            name,
			"short_name":      r.get(sd.header, "门店简称"),
			"area_code":       area,
			"province":        r.get(sd.header, "省"),
			"city":            r.get(sd.header, "市"),
			"district":        r.get(sd.header, "区县"),
			"address":         r.get(sd.header, "详细地址"),
			"manager":         r.get(sd.header, "店长"),
			"manager_mobile":  r.get(sd.header, "店长手机"),
			"phone":           r.get(sd.header, "联系电话"),
		}
		if hasStatus {
			fields["status"] = status
		}
		if err != nil {
			if !repository.IsNotFound(err) {
				sr.Failed++
				s.fail(res, SheetStore, r.num, "门店编码", code, "查询失败："+err.Error())
				continue
			}
			newStatus := int8(model.StatusEnabled)
			if hasStatus {
				newStatus = status
			}
			ns := &model.Store{
				Code: code, EnterpriseCode: ent, Name: name, AreaCode: area,
				ShortName: fields["short_name"].(string), Province: fields["province"].(string),
				City: fields["city"].(string), District: fields["district"].(string),
				Address: fields["address"].(string), Manager: fields["manager"].(string),
				ManagerMobile: fields["manager_mobile"].(string), Phone: fields["phone"].(string),
				DeptID: deptID, DeptName: deptName, Status: newStatus,
			}
			if err := s.repos.Store.Create(ns); err != nil {
				sr.Failed++
				s.fail(res, SheetStore, r.num, "门店编码", code, "新建失败："+err.Error())
				continue
			}
			sr.Created++
			res.StoreCreated++
			continue
		}

		changed := false
		if st.Name != name || st.AreaCode != area || st.EnterpriseCode != ent {
			changed = true
		}
		for _, k := range []string{"short_name", "province", "city", "district", "address",
			"manager", "manager_mobile", "phone"} {
			if v := fields[k].(string); v != "" {
				switch k {
				case "short_name":
					changed = changed || st.ShortName != v
				case "province":
					changed = changed || st.Province != v
				case "city":
					changed = changed || st.City != v
				case "district":
					changed = changed || st.District != v
				case "address":
					changed = changed || st.Address != v
				case "manager":
					changed = changed || st.Manager != v
				case "manager_mobile":
					changed = changed || st.ManagerMobile != v
				case "phone":
					changed = changed || st.Phone != v
				}
			} else {
				delete(fields, k)
			}
		}
		if hasStatus && st.Status != status {
			changed = true
		} else if !hasStatus {
			delete(fields, "status")
		}
		if deptID > 0 && st.DeptID != deptID {
			changed = true
		}
		if !changed {
			sr.Unchanged++
			continue
		}
		fields["dept_id"] = deptID
		fields["dept_name"] = deptName
		if deptID == 0 {
			delete(fields, "dept_id")
			delete(fields, "dept_name")
		}
		if err := s.repos.Store.Updates(st.ID, fields); err != nil {
			sr.Failed++
			s.fail(res, SheetStore, r.num, "门店编码", code, "更新失败："+err.Error())
			continue
		}
		sr.Updated++
		res.StoreUpdated++
	}
	return sr
}
