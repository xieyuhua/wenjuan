package service

import (
	"io"
	"strings"
	"time"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/repository"
	"github.com/xuri/excelize/v2"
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

func parseStatus(v string) int8 {
	switch strings.ToLower(cleanCell(v)) {
	case "0", "停用", "禁用", "无效", "false", "no":
		return model.StatusDisabled
	default:
		return model.StatusEnabled
	}
}

// parseStatusOpt 与 parseStatus 相同，但空白值返回「未指定」。
// 导入更新已有数据时应使用它：留空表示保持原状态，避免把已停用账号/门店/部门重新启用。
func parseStatusOpt(v string) (int8, bool) {
	if strings.TrimSpace(cleanCell(v)) == "" {
		return 0, false
	}
	return parseStatus(v), true
}

// ---------- 导出核查 ----------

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
