package service

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/repository"
)

// 统一导入 / 导出核查使用的 Sheet 名称
const (
	SheetDept   = "组织架构"
	SheetStore  = "门店"
	SheetMember = "门店人员"
	SheetCheck  = "关联核查"
	SheetHelp   = "填写说明"
)

// 各 Sheet 表头（顺序即模板列顺序）
var (
	DeptHeaders  = []string{"企业编码", "区域编码", "区域名称", "上级区域编码", "负责人", "状态"}
	StoreHeaders = []string{"企业编码", "门店编码", "门店名称", "区域编码", "门店简称",
		"省", "市", "区县", "详细地址", "店长", "店长手机", "联系电话", "状态"}
	MemberHeaders = []string{"企业编码", "门店编码", "工号", "姓名", "手机号",
		"岗位固定编码", "所属区域编码", "状态"}
)

// ImportService 组织架构 / 门店 / 门店人员 的统一 Excel 导入、模板下载与导出核查
type ImportService struct {
	repos *repository.Repos
	org   *OrgService
}

func NewImportService(repos *repository.Repos, org *OrgService) *ImportService {
	return &ImportService{repos: repos, org: org}
}

// ---------- 模板 ----------

// Template 生成导入模板（三个数据 Sheet + 填写说明）。
func (s *ImportService) Template() ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	first := f.GetSheetName(0)

	if err := setupSheet(f, first, SheetDept, DeptHeaders, []float64{12, 14, 22, 14, 12, 10},
		[][]string{
			{"SAMPLE", "AREA01", "华东大区", "", "张三", "启用"},
			{"SAMPLE", "AREA0101", "上海一部", "AREA01", "李四", "启用"},
		}); err != nil {
		return nil, err
	}
	if err := setupSheet(f, "", SheetStore, StoreHeaders,
		[]float64{12, 14, 24, 14, 14, 10, 10, 10, 28, 10, 14, 14, 10},
		[][]string{
			{"SAMPLE", "SH001", "上海南京东路店", "AREA0101", "南东店", "上海", "上海市", "黄浦区",
				"南京东路 100 号", "张三", "13800000001", "021-00000000", "启用"},
		}); err != nil {
		return nil, err
	}
	if err := setupSheet(f, "", SheetMember, MemberHeaders, []float64{12, 14, 16, 12, 16, 18, 14, 10},
		[][]string{
			{"SAMPLE", "SH001", "zhangsan", "张三", "13800000001", "STORE_MANAGER", "AREA0101", "启用"},
			{"SAMPLE", "SH001", "lisi", "李四", "13800000002", "", "AREA0101", "启用"},
		}); err != nil {
		return nil, err
	}
	if err := s.helpSheet(f); err != nil {
		return nil, err
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (s *ImportService) helpSheet(f *excelize.File) error {
	idx, err := f.NewSheet(SheetHelp)
	if err != nil && !strings.Contains(err.Error(), "already exists") {
		return err
	}
	if idx > 0 {
		f.SetActiveSheet(idx)
	}
	titleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14, Color: "1F2937"},
		Alignment: &excelize.Alignment{Vertical: "center"},
	})
	headStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"2563EB"}},
	})
	lines := [][]string{
		{"一、填写说明", ""},
		{"1. 一个文件包含三个 Sheet：「组织架构」「门店」「门店人员」，请勿改表头名称与顺序。", ""},
		{"2. 状态列填「启用」或「停用」，留空视为启用。", ""},
		{"3. 编码规则：企业内部唯一即可；跨企业同名编码由「企业编码」区分。", ""},
		{"4. 模板中的示例行会在导入时被跳过（企业编码为 SAMPLE 且编码为示例值），可直接删除。", ""},
		{"二、关联规则", ""},
		{"门店.区域编码  →  组织架构.区域编码（同一企业编码内），据此自动关联门店归属部门", ""},
		{"门店人员.门店编码  →  门店.门店编码（同一企业编码内），据此关联人员所属门店", ""},
		{"门店人员.所属区域编码  →  组织架构.区域编码，留空则跟随门店归属部门", ""},
		{"三、岗位固定编码", ""},
		{model.PositionCodeStoreManager + "  店长（导入后自动回填门店店长）", ""},
		{model.PositionCodeAreaManager + "  区域经理（导入后自动回填区域负责人）", ""},
		{"可用中文别名：店长 / 区域经理 / 大区经理", ""},
		{"四、导入结果", ""},
		{"导入后在页面查看「新增 / 更新 / 未变 / 失败」统计与逐行错误原因，修正后可重复导入（按编码覆盖更新）。", ""},
	}
	for i, line := range lines {
		cell, _ := excelize.CoordinatesToCellName(1, i+1)
		_ = f.SetCellValue(SheetHelp, cell, line[0])
		if i == 0 {
			_ = f.SetCellStyle(SheetHelp, cell, cell, titleStyle)
		} else if strings.HasPrefix(line[0], "一、") || strings.HasPrefix(line[0], "二、") ||
			strings.HasPrefix(line[0], "三、") || strings.HasPrefix(line[0], "四、") {
			_ = f.SetCellStyle(SheetHelp, cell, cell, headStyle)
		}
	}
	_ = f.SetColWidth(SheetHelp, "A", "A", 96)
	_ = f.SetRowHeight(SheetHelp, 1, 26)
	return nil
}

func setupSheet(f *excelize.File, rename, sheet string, headers []string, widths []float64, samples [][]string) error {
	if rename != "" && rename != sheet {
		if err := f.SetSheetName(rename, sheet); err != nil {
			return err
		}
	} else if rename == "" {
		if _, err := f.NewSheet(sheet); err != nil && !strings.Contains(err.Error(), "already exists") {
			return err
		}
	}
	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF", Size: 11},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"2563EB"}},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    thinBorder(),
	})
	sampleStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Color: "9CA3AF", Size: 10},
		Alignment: &excelize.Alignment{Vertical: "center"},
		Border:    thinBorder(),
	})
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
		_ = f.SetCellStyle(sheet, cell, cell, headerStyle)
	}
	for r, row := range samples {
		for c, v := range row {
			cell, _ := excelize.CoordinatesToCellName(c+1, r+2)
			_ = f.SetCellValue(sheet, cell, v)
			_ = f.SetCellStyle(sheet, cell, cell, sampleStyle)
		}
	}
	if len(widths) > 0 {
		for i, w := range widths {
			name, _ := excelize.ColumnNumberToName(i + 1)
			_ = f.SetColWidth(sheet, name, name, w)
		}
	}
	_ = f.SetRowHeight(sheet, 1, 24)
	_ = f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
	lastCol, _ := excelize.ColumnNumberToName(len(headers))
	_ = f.AutoFilter(sheet, "A1:"+lastCol+"1", nil)
	return nil
}

// ---------- 导入 ----------

type dataRow struct {
	num   int
	cells []string
}

func (r dataRow) get(h map[string]int, key string) string {
	i, ok := h[key]
	if !ok || i >= len(r.cells) {
		return ""
	}
	return cleanCell(r.cells[i])
}

type sheetData struct {
	name   string
	header map[string]int
	rows   []dataRow
}

func readSheet(f *excelize.File, sheet string) (*sheetData, error) {
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, nil // 该 Sheet 不存在视为空
	}
	if len(rows) < 2 {
		return &sheetData{name: sheet, header: map[string]int{}}, nil
	}
	header := make(map[string]int, len(rows[0]))
	for i, h := range rows[0] {
		header[cleanCell(h)] = i
	}
	out := &sheetData{name: sheet, header: header}
	for i, row := range rows[1:] {
		empty := true
		for _, c := range row {
			if cleanCell(c) != "" {
				empty = false
				break
			}
		}
		if empty {
			continue
		}
		// 跳过模板示例行
		if len(row) > 0 && cleanCell(row[0]) == "SAMPLE" {
			continue
		}
		out.rows = append(out.rows, dataRow{num: i + 2, cells: row})
	}
	return out, nil
}

func cleanCell(v string) string {
	return strings.TrimSpace(strings.ReplaceAll(v, "\u3000", ""))
}

// Import 解析并入库（组织架构 → 门店 → 门店人员，顺序保证关联可解析）。
func (s *ImportService) Import(rd io.Reader) (*dto.ImportResult, error) {
	start := time.Now()
	f, err := excelize.OpenReader(rd)
	if err != nil {
		return nil, apperr.BadRequest("文件解析失败，请上传 .xlsx 模板：%s", err.Error())
	}
	defer f.Close()

	depts, err := readSheet(f, SheetDept)
	if err != nil {
		return nil, err
	}
	stores, err := readSheet(f, SheetStore)
	if err != nil {
		return nil, err
	}
	members, err := readSheet(f, SheetMember)
	if err != nil {
		return nil, err
	}
	if depts == nil && stores == nil && members == nil {
		return nil, apperr.BadRequest("未找到「%s」「%s」「%s」工作表，请使用系统下载的模板", SheetDept, SheetStore, SheetMember)
	}
	total := 0
	for _, sd := range []*sheetData{depts, stores, members} {
		if sd != nil {
			total += len(sd.rows)
		}
	}
	if total == 0 {
		return nil, apperr.BadRequest("文件里没有可导入的数据行")
	}

	res := &dto.ImportResult{}
	if depts != nil {
		sr := s.importDepts(depts, res)
		res.Sheets = append(res.Sheets, sr)
	}
	if stores != nil {
		sr := s.importStores(stores, res)
		res.Sheets = append(res.Sheets, sr)
	}
	if members != nil {
		sr := s.importMembers(members, res)
		res.Sheets = append(res.Sheets, sr)
	}
	res.DurationMs = time.Since(start).Milliseconds()
	if res.Errors == nil {
		res.Errors = []dto.ImportRowError{}
	}
	return res, nil
}

func (s *ImportService) fail(res *dto.ImportResult, sheet string, row int, field, value, msg string) {
	if len(res.Errors) >= 500 {
		return
	}
	res.Errors = append(res.Errors, dto.ImportRowError{Sheet: sheet, Row: row, Field: field, Value: value, Msg: msg})
}

func deptKey(enterprise, code string) string {
	return enterprise + "\u0001" + code
}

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
		items = append(items, pending{r.num, ent, code, name, parent, leader, parseStatus(r.get(sd.header, "状态"))})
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
			if d.Status != it.status {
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
		d := &model.Department{
			Name: it.name, Code: it.code, EnterpriseCode: it.enterprise,
			Status: it.status, LeaderName: it.leader, Path: "/", Level: 1,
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
			"status":          parseStatus(r.get(sd.header, "状态")),
		}
		if err != nil {
			if !repository.IsNotFound(err) {
				sr.Failed++
				s.fail(res, SheetStore, r.num, "门店编码", code, "查询失败："+err.Error())
				continue
			}
			ns := &model.Store{
				Code: code, EnterpriseCode: ent, Name: name, AreaCode: area,
				ShortName: fields["short_name"].(string), Province: fields["province"].(string),
				City: fields["city"].(string), District: fields["district"].(string),
				Address: fields["address"].(string), Manager: fields["manager"].(string),
				ManagerMobile: fields["manager_mobile"].(string), Phone: fields["phone"].(string),
				DeptID: deptID, DeptName: deptName, Status: fields["status"].(int8),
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
		if st.Status != fields["status"].(int8) {
			changed = true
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
		status := parseStatus(r.get(sd.header, "状态"))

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
			if e.Status != status {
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
			ne := &model.Employee{
				Username: username, PasswordHash: hash, Name: name, EmployeeNo: username,
				Mobile: mobile, EnterpriseCode: ent, Role: model.RoleUser, Status: status,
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

func (s *ImportService) fillDeptSnapshot(e *model.Employee) {
	s.org.fillDeptSnapshot(e)
}

func parseStatus(v string) int8 {
	switch strings.ToLower(cleanCell(v)) {
	case "0", "停用", "禁用", "无效", "false", "no":
		return model.StatusDisabled
	default:
		return model.StatusEnabled
	}
}

// ---------- 导出核查 ----------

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

func writeRow(f *excelize.File, sheet string, row int, values []string, style int) {
	for c, v := range values {
		cell, _ := excelize.CoordinatesToCellName(c+1, row)
		_ = f.SetCellValue(sheet, cell, v)
		if style != 0 {
			_ = f.SetCellStyle(sheet, cell, cell, style)
		}
	}
}

func statusText(s int8) string {
	if s == model.StatusDisabled {
		return "停用"
	}
	return "启用"
}

// empNoOf 导出用的工号：优先人员工号，缺失时回落到登录账号。
func empNoOf(e model.Employee) string {
	if strings.TrimSpace(e.EmployeeNo) != "" {
		return e.EmployeeNo
	}
	return e.Username
}
