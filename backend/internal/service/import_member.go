package service

import (
	"fmt"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/repository"
)

// importMembers 导入门店人员（门店编码 → 门店；岗位固定编码 → 店长/区域经理）。
func (s *ImportService) importMembers(sd *sheetData, res *dto.ImportResult) dto.ImportSheetResult {
	sr := dto.ImportSheetResult{Sheet: SheetMember, Total: len(sd.rows)}
	depts, _ := s.repos.Dept.ListAll()
	deptIdx := make(map[string]*model.Department, len(depts))
	for i := range depts {
		deptIdx[deptKey(depts[i].EnterpriseCode, depts[i].Code)] = &depts[i]
	}
	seen := map[string]int{}

	for _, r := range sd.rows {
		ent := r.get(sd.header, "企业编码")
		storeCode := r.get(sd.header, "门店编码")
		username := r.get(sd.header, "工号")
		name := r.get(sd.header, "姓名")
		mobile := r.get(sd.header, "手机号")
		rawPosition := r.get(sd.header, "岗位固定编码")
		areaCode := r.get(sd.header, "所属区域编码")
		// 状态留空 = 未指定：更新已有账号时保持原状态，避免把已停用账号重新启用
		status, hasStatus := parseStatusOpt(r.get(sd.header, "状态"))

		if username == "" {
			sr.Failed++
			s.fail(res, SheetMember, r.num, "工号", "", "工号（登录账号）不能为空")
			continue
		}
		if name == "" {
			sr.Failed++
			s.fail(res, SheetMember, r.num, "姓名", username, "姓名不能为空")
			continue
		}
		if first, ok := seen[username]; ok {
			sr.Failed++
			s.fail(res, SheetMember, r.num, "工号", username, fmt.Sprintf("与第 %d 行的工号重复", first))
			continue
		}
		seen[username] = r.num

		positionCode := ""
		if rawPosition != "" {
			positionCode = model.NormalizePositionCode(rawPosition)
			if positionCode == "" {
				sr.Failed++
				s.fail(res, SheetMember, r.num, "岗位固定编码", rawPosition,
					"岗位固定编码不支持，可用："+model.PositionCodeStoreManager+"（店长）、"+model.PositionCodeAreaManager+"（区域经理）")
				continue
			}
		}

		var store *model.Store
		if storeCode == "" {
			if positionCode == model.PositionCodeStoreManager {
				s.fail(res, SheetMember, r.num, "门店编码", "", "店长必须填写门店编码，该人员未关联门店")
			}
		} else {
			st, err := s.repos.Store.FindByEnterpriseCode(ent, storeCode)
			if err != nil {
				s.fail(res, SheetMember, r.num, "门店编码", storeCode,
					"门店编码不存在，该人员已导入但未关联门店（请先导入门店或检查企业编码是否一致）")
			} else {
				store = st
			}
		}

		var deptID uint64
		if areaCode != "" {
			if d, ok := deptIdx[deptKey(ent, areaCode)]; ok {
				deptID = d.ID
			} else {
				s.fail(res, SheetMember, r.num, "所属区域编码", areaCode, "所属区域编码不存在，改为跟随门店归属部门")
			}
		}
		if deptID == 0 && store != nil {
			deptID = store.DeptID
		}

		e, err := s.repos.Employee.FindByUsername(username)
		if err != nil && repository.IsNotFound(err) {
			// 工号与登录账号不一致时，先按人员工号、再按手机号兜底匹配已有人员
			if byNo, nerr := s.repos.Employee.FindByEmployeeNo(username); nerr == nil {
				e, err = byNo, nil
			} else if mobile != "" {
				if byMobile, merr := s.repos.Employee.FindByMobile(mobile); merr == nil {
					e, err = byMobile, nil
				}
			}
		}
		if err != nil && !repository.IsNotFound(err) {
			sr.Failed++
			s.fail(res, SheetMember, r.num, "工号", username, "查询失败："+err.Error())
			continue
		}
		if err == nil {
			// 超管 / 管理员账号不允许通过表格导入改写（防止误停用、误降级或迁移）
			if e.Role == model.RoleSuperAdmin || e.Role == model.RoleAdmin {
				sr.Failed++
				s.fail(res, SheetMember, r.num, "工号", username, "该工号对应管理员账号，已跳过（请在组织架构中维护）")
				continue
			}
			changed := false
			if e.Name != name {
				e.Name = name
				changed = true
			}
			if mobile != "" && e.Mobile != mobile {
				e.Mobile = mobile
				changed = true
			}
			if e.EmployeeNo != username {
				e.EmployeeNo = username
				changed = true
			}
			if ent != "" && e.EnterpriseCode != ent {
				e.EnterpriseCode = ent
				changed = true
			}
			if positionCode != "" && e.PositionCode != positionCode {
				e.PositionCode = positionCode
				e.PositionName = model.PositionNameOf(positionCode)
				changed = true
			}
			if store != nil && (e.StoreID != store.ID || e.StoreCode != store.Code) {
				e.StoreID, e.StoreCode, e.StoreName = store.ID, store.Code, store.Name
				changed = true
			}
			if deptID > 0 && e.DeptID != deptID {
				e.DeptID = deptID
				s.fillDeptSnapshot(e)
				changed = true
			}
			// 状态留空时保持原状态（hasStatus=false），避免「空白即启用」复活已停用账号
			if hasStatus && e.Status != status {
				e.Status = status
				changed = true
			}
			if !changed {
				sr.Unchanged++
			} else if err := s.repos.Employee.Save(e); err != nil {
				sr.Failed++
				s.fail(res, SheetMember, r.num, "工号", username, "更新失败："+err.Error())
				continue
			} else {
				sr.Updated++
				res.MemberUpdated++
			}
		} else {
			hash, _ := HashPassword("123456")
			newStatus := int8(model.StatusEnabled)
			if hasStatus {
				newStatus = status
			}
			ne := &model.Employee{
				Username: username, PasswordHash: hash, Name: name, EmployeeNo: username,
				Mobile: mobile, EnterpriseCode: ent, Role: model.RoleUser, Status: newStatus,
				PositionCode: positionCode, PositionName: model.PositionNameOf(positionCode),
				DeptID: deptID,
			}
			if store != nil {
				ne.StoreID, ne.StoreCode, ne.StoreName = store.ID, store.Code, store.Name
			}
			s.fillDeptSnapshot(ne)
			if err := s.repos.Employee.Create(ne); err != nil {
				sr.Failed++
				s.fail(res, SheetMember, r.num, "工号", username, "新建失败："+err.Error())
				continue
			}
			e = ne
			sr.Created++
			res.MemberCreated++
		}

		if store != nil {
			res.LinkedMembers++
			// 店长 / 区域经理：回填门店店长、区域负责人
			if positionCode == model.PositionCodeStoreManager && store.Manager != name {
				upd := map[string]interface{}{"manager": name}
				if mobile != "" && store.ManagerMobile != mobile {
					upd["manager_mobile"] = mobile
				}
				if err := s.repos.Store.Updates(store.ID, upd); err == nil {
					res.ManagerFilled++
				}
			}
			if positionCode == model.PositionCodeAreaManager && deptID > 0 {
				if d, derr := s.repos.Dept.FindByID(deptID); derr == nil && d.LeaderName != name {
					d.LeaderName = name
					_ = s.repos.Dept.Save(d)
				}
			}
		}
	}
	return sr
}
