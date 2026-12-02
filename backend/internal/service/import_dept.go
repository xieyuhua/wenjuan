package service

import (
	"fmt"
	"strconv"

	"formcenter/internal/dto"
	"formcenter/internal/model"
)

// importDepts 导入组织架构（按 企业编码 + 区域编码 upsert，上级用坐标编码解析）。
func (s *ImportService) importDepts(sd *sheetData, res *dto.ImportResult) dto.ImportSheetResult {
	sr := dto.ImportSheetResult{Sheet: SheetDept, Total: len(sd.rows)}
	list, err := s.repos.Dept.ListAll()
	if err != nil {
		sr.Failed = len(sd.rows)
		s.fail(res, SheetDept, 0, "", "", "读取组织架构失败："+err.Error())
		return sr
	}
	idx := make(map[string]int, len(list))
	for i := range list {
		idx[deptKey(list[i].EnterpriseCode, list[i].Code)] = i
	}

	type pending struct {
		rowNum     int
		enterprise string
		code       string
		name       string
		parentCode string
		leader     string
		status     int8
		hasStatus  bool
	}
	var items []pending
	seen := map[string]int{}

	for _, r := range sd.rows {
		ent := r.get(sd.header, "企业编码")
		code := r.get(sd.header, "区域编码")
		name := r.get(sd.header, "区域名称")
		parent := r.get(sd.header, "上级区域编码")
		leader := r.get(sd.header, "负责人")
		if code == "" {
			sr.Failed++
			s.fail(res, SheetDept, r.num, "区域编码", "", "区域编码不能为空（门店通过区域编码关联组织架构）")
			continue
		}
		if name == "" {
			sr.Failed++
			s.fail(res, SheetDept, r.num, "区域名称", code, "区域名称不能为空")
			continue
		}
		key := deptKey(ent, code)
		if first, ok := seen[key]; ok {
			sr.Failed++
			s.fail(res, SheetDept, r.num, "区域编码", code, fmt.Sprintf("与第 %d 行的区域编码重复", first))
			continue
		}
		seen[key] = r.num
		st, hasSt := parseStatusOpt(r.get(sd.header, "状态"))
		items = append(items, pending{r.num, ent, code, name, parent, leader, st, hasSt})
	}

	// 第一步：确保节点存在
	for _, it := range items {
		key := deptKey(it.enterprise, it.code)
		if i, ok := idx[key]; ok {
			d := &list[i]
			changed := false
			if d.Name != it.name {
				d.Name = it.name
				changed = true
			}
			if d.EnterpriseCode != it.enterprise {
				d.EnterpriseCode = it.enterprise
				changed = true
			}
			if it.leader != "" && d.LeaderName != it.leader {
				d.LeaderName = it.leader
				changed = true
			}
			// 状态留空时保持原状态，避免把已停用部门重新启用
			if it.hasStatus && d.Status != it.status {
				d.Status = it.status
				changed = true
			}
			if changed {
				if err := s.repos.Dept.Save(d); err != nil {
					sr.Failed++
					s.fail(res, SheetDept, it.rowNum, "", it.code, "保存失败："+err.Error())
					continue
				}
				sr.Updated++
				res.DeptUpdated++
			} else {
				sr.Unchanged++
			}
			continue
		}
		newStatus := int8(model.StatusEnabled)
		if it.hasStatus {
			newStatus = it.status
		}
		d := &model.Department{
			Name: it.name, Code: it.code, EnterpriseCode: it.enterprise,
			Status: newStatus, LeaderName: it.leader, Path: "/", Level: 1,
		}
		if err := s.repos.Dept.Create(d); err != nil {
			sr.Failed++
			s.fail(res, SheetDept, it.rowNum, "", it.code, "新建失败："+err.Error())
			continue
		}
		d.Path = "/" + strconv.FormatUint(d.ID, 10) + "/"
		if err := s.repos.Dept.Save(d); err != nil {
			sr.Failed++
			s.fail(res, SheetDept, it.rowNum, "", it.code, "保存失败："+err.Error())
			continue
		}
		list = append(list, *d)
		idx[deptKey(it.enterprise, it.code)] = len(list) - 1
		sr.Created++
		res.DeptCreated++
	}

	// 第二步：解析上级区域编码
	for _, it := range items {
		if it.parentCode == "" {
			continue
		}
		i, ok := idx[deptKey(it.enterprise, it.code)]
		if !ok {
			continue
		}
		pi, ok := idx[deptKey(it.enterprise, it.parentCode)]
		if !ok {
			s.fail(res, SheetDept, it.rowNum, "上级区域编码", it.parentCode,
				"上级区域编码不存在，已按顶级部门处理（请先导入上级区域）")
			continue
		}
		if list[i].ID == list[pi].ID {
			s.fail(res, SheetDept, it.rowNum, "上级区域编码", it.parentCode, "上级区域不能是自己")
			continue
		}
		if list[i].ParentID != list[pi].ID {
			list[i].ParentID = list[pi].ID
			if err := s.repos.Dept.Save(&list[i]); err != nil {
				s.fail(res, SheetDept, it.rowNum, "上级区域编码", it.parentCode, "设置上级失败："+err.Error())
			}
		}
	}

	if err := s.refreshDeptPaths(); err != nil {
		s.fail(res, SheetDept, 0, "", "", "刷新部门层级失败："+err.Error())
	}
	return sr
}

// refreshDeptPaths 按 parent_id 重算全部部门的 path / level（导入后保证层级正确）。
func (s *ImportService) refreshDeptPaths() error {
	list, err := s.repos.Dept.ListAll()
	if err != nil {
		return err
	}
	children := make(map[uint64][]int, len(list))
	for i := range list {
		children[list[i].ParentID] = append(children[list[i].ParentID], i)
	}
	var walk func(parentID uint64, parentPath string, level int) error
	walk = func(parentID uint64, parentPath string, level int) error {
		for _, i := range children[parentID] {
			d := &list[i]
			path := parentPath + strconv.FormatUint(d.ID, 10) + "/"
			if d.Path != path || d.Level != level {
				d.Path = path
				d.Level = level
				if err := s.repos.Dept.Save(d); err != nil {
					return err
				}
			}
			if err := walk(d.ID, path, level+1); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(0, "/", 1)
}

func (s *ImportService) fillDeptSnapshot(e *model.Employee) {
	s.org.fillDeptSnapshot(e)
}
