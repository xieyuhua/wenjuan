package service

import (
	"strings"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"github.com/xuri/excelize/v2"
)

// CheckRelations 关联核查：返回门店 ↔ 组织架构、人员 ↔ 门店 的断链问题。
func (s *ImportService) CheckRelations() ([]dto.ImportRowError, error) {
	var issues []dto.ImportRowError
	depts, err := s.repos.Dept.ListAll()
	if err != nil {
		return nil, err
	}
	deptIdx := make(map[string]*model.Department, len(depts))
	for i := range depts {
		if depts[i].Code != "" {
			deptIdx[deptKey(depts[i].EnterpriseCode, depts[i].Code)] = &depts[i]
		}
	}
	stores, err := s.repos.Store.ListAll()
	if err != nil {
		return nil, err
	}
	storeIdx := make(map[string]*model.Store, len(stores))
	for i := range stores {
		storeIdx[deptKey(stores[i].EnterpriseCode, stores[i].Code)] = &stores[i]
		if stores[i].AreaCode == "" {
			issues = append(issues, dto.ImportRowError{Sheet: SheetStore, Field: "区域编码",
				Value: stores[i].Code, Msg: "门店「" + stores[i].Name + "」未填写区域编码，未关联组织架构"})
		} else if _, ok := deptIdx[deptKey(stores[i].EnterpriseCode, stores[i].AreaCode)]; !ok {
			issues = append(issues, dto.ImportRowError{Sheet: SheetStore, Field: "区域编码",
				Value: stores[i].AreaCode, Msg: "门店「" + stores[i].Name + "」的区域编码在组织架构中不存在"})
		}
		if stores[i].DeptID != 0 && stores[i].AreaCode != "" {
			if d, ok := deptIdx[deptKey(stores[i].EnterpriseCode, stores[i].AreaCode)]; ok && d.ID != stores[i].DeptID {
				issues = append(issues, dto.ImportRowError{Sheet: SheetStore, Field: "归属部门",
					Value: stores[i].Code, Msg: "门店「" + stores[i].Name + "」的区域编码与归属部门不一致"})
			}
		}
		if stores[i].Manager == "" {
			issues = append(issues, dto.ImportRowError{Sheet: SheetStore, Field: "店长",
				Value: stores[i].Code, Msg: "门店「" + stores[i].Name + "」未识别到店长（门店人员表中用 " +
					model.PositionCodeStoreManager + " 标识）"})
		}
	}
	emps, err := s.repos.Employee.ListAll()
	if err != nil {
		return nil, err
	}
	for i := range emps {
		e := &emps[i]
		if e.StoreCode == "" {
			continue
		}
		if _, ok := storeIdx[deptKey(e.EnterpriseCode, e.StoreCode)]; !ok {
			issues = append(issues, dto.ImportRowError{Sheet: SheetMember, Field: "门店编码",
				Value: e.StoreCode, Msg: "员工「" + e.Name + "」的门店编码在门店表中不存在"})
		}
	}
	if issues == nil {
		issues = []dto.ImportRowError{}
	}
	return issues, nil
}

// Export 导出当前组织架构 / 门店 / 门店人员（与导入模板同结构，可直接回导）+ 关联核查 Sheet。
func (s *ImportService) Export() ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	first := f.GetSheetName(0)
	if err := setupSheet(f, first, SheetDept, DeptHeaders, []float64{12, 14, 22, 14, 12, 10}, nil); err != nil {
		return nil, err
	}
	if err := setupSheet(f, "", SheetStore, StoreHeaders,
		[]float64{12, 14, 24, 14, 14, 10, 10, 10, 28, 10, 14, 14, 10}, nil); err != nil {
		return nil, err
	}
	if err := setupSheet(f, "", SheetMember, MemberHeaders, []float64{12, 14, 16, 12, 16, 18, 14, 10}, nil); err != nil {
		return nil, err
	}

	bodyStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10},
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border:    thinBorder(),
	})

	depts, err := s.repos.Dept.ListAll()
	if err != nil {
		return nil, err
	}
	for i, d := range depts {
		parent := ""
		if d.ParentID > 0 {
			if p, err := s.repos.Dept.FindByID(d.ParentID); err == nil {
				parent = p.Code
			}
		}
		writeRow(f, SheetDept, i+2, []string{
			d.EnterpriseCode, d.Code, d.Name, parent, d.LeaderName, statusText(d.Status),
		}, bodyStyle)
	}
	stores, err := s.repos.Store.ListAll()
	if err != nil {
		return nil, err
	}
	for i, st := range stores {
		writeRow(f, SheetStore, i+2, []string{
			st.EnterpriseCode, st.Code, st.Name, st.AreaCode, st.ShortName,
			st.Province, st.City, st.District, st.Address, st.Manager, st.ManagerMobile,
			st.Phone, statusText(st.Status),
		}, bodyStyle)
	}
	emps, err := s.repos.Employee.ListAll()
	if err != nil {
		return nil, err
	}
	row := 2
	deptCodeByID := make(map[uint64]string, len(depts))
	for _, d := range depts {
		deptCodeByID[d.ID] = d.Code
	}
	for _, e := range emps {
		if e.StoreCode == "" && e.PositionCode == "" {
			continue // 仅导出与门店相关的人员
		}
		writeRow(f, SheetMember, row, []string{
			e.EnterpriseCode, e.StoreCode, empNoOf(e), e.Name, e.Mobile,
			e.PositionCode, deptCodeByID[e.DeptID], statusText(e.Status),
		}, bodyStyle)
		row++
	}

	// 关联核查
	idx, err := f.NewSheet(SheetCheck)
	if err != nil && !strings.Contains(err.Error(), "already exists") {
		return nil, err
	}
	if idx > 0 {
		f.SetActiveSheet(idx)
	}
	issues, err := s.CheckRelations()
	if err != nil {
		return nil, err
	}
	headStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"DC2626"}},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	for c, h := range []string{"来源", "字段", "编码/工号", "问题"} {
		cell, _ := excelize.CoordinatesToCellName(c+1, 1)
		_ = f.SetCellValue(SheetCheck, cell, h)
		_ = f.SetCellStyle(SheetCheck, cell, cell, headStyle)
	}
	for i, it := range issues {
		writeRow(f, SheetCheck, i+2, []string{it.Sheet, it.Field, it.Value, it.Msg}, bodyStyle)
	}
	if len(issues) == 0 {
		writeRow(f, SheetCheck, 2, []string{"-", "-", "-", "未发现问题：门店已关联组织架构，人员已关联门店"}, bodyStyle)
	}
	_ = f.SetColWidth(SheetCheck, "A", "A", 12)
	_ = f.SetColWidth(SheetCheck, "B", "B", 16)
	_ = f.SetColWidth(SheetCheck, "C", "C", 18)
	_ = f.SetColWidth(SheetCheck, "D", "D", 72)
	_ = f.SetRowHeight(SheetCheck, 1, 24)

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
