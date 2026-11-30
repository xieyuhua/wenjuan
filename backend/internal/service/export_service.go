package service

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"formcenter/internal/config"
	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/formfield"
	"formcenter/internal/repository"
)

// ExportService 导出（Excel），导出结果自带企业内部组织层级列
type ExportService struct {
	repos   *repository.Repos
	cfg     *config.Config
	setting *SettingService
	org     *OrgService
}

func NewExportService(repos *repository.Repos, cfg *config.Config, setting *SettingService, org *OrgService) *ExportService {
	return &ExportService{repos: repos, cfg: cfg, setting: setting, org: org}
}

// ExportResult 导出结果
type ExportResult struct {
	Data     []byte
	Filename string
	Rows     int
}

// Export 导出提交记录为 xlsx。
func (s *ExportService) Export(emp *model.Employee, q dto.SubmissionQuery) (*ExportResult, error) {
	if !s.setting.Bool(SwitchExport, true) {
		return nil, apperr.Forbidden("导出功能已关闭")
	}

	filter := repository.SubmissionFilter{
		FormID: q.FormID, FormType: q.FormType, StoreID: q.StoreID,
		Status: q.Status, VerifyStatus: q.VerifyStatus, Keyword: q.Keyword,
	}
	if q.Mine {
		if !s.setting.Bool(SwitchSelfView, true) {
			return nil, apperr.Forbidden("导出功能已关闭")
		}
		filter.EmployeeID = emp.ID
	} else {
		if !emp.IsAdminLike() {
			return nil, apperr.Forbidden("无权导出全部记录")
		}
		if scope := s.org.ScopeDeptPath(emp); scope != "" {
			filter.DeptPath = scope
		}
	}
	if q.DeptID > 0 {
		filter.DeptID = q.DeptID
	}
	if q.EmployeeID > 0 {
		filter.EmployeeID = q.EmployeeID
	}
	start, err := parseDayStart(q.StartDate)
	if err != nil {
		return nil, apperr.BadRequest("开始日期格式不正确")
	}
	end, err := parseDayEnd(q.EndDate)
	if err != nil {
		return nil, apperr.BadRequest("结束日期格式不正确")
	}
	filter.StartTime, filter.EndTime = start, end

	// 表单字段列（单表单导出时按字段展开）
	var form *model.Form
	var fields []model.FormField
	if q.FormID > 0 {
		form, err = s.repos.Form.FindByID(q.FormID)
		if err != nil {
			return nil, apperr.NotFound("表单不存在")
		}
		if !form.AllowExport && !emp.IsAdminLike() {
			return nil, apperr.Forbidden("该表单未开放导出")
		}
		fields, _ = form.ParseFields()
	}

	rows, err := s.repos.Submission.ListAll(filter, s.cfg.Export.MaxRows)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, apperr.BadRequest("没有符合条件的记录可导出")
	}

	// 组织层级列数：取数据中最大层级，最少 3 列，最多 5 列
	maxLevel := 3
	for _, r := range rows {
		if r.DeptLevel > maxLevel {
			maxLevel = r.DeptLevel
		}
	}
	if maxLevel > 5 {
		maxLevel = 5
	}

	headers := make([]string, 0, 12+maxLevel+len(fields))
	headers = append(headers, "序号", "提交时间")
	if form == nil {
		headers = append(headers, "表单名称", "表单类型")
	}
	for i := 1; i <= maxLevel; i++ {
		headers = append(headers, fmt.Sprintf("%d级部门", i))
	}
	headers = append(headers, "完整部门层级", "提交人", "工号", "手机号", "门店")
	fieldKeys := make([]string, 0, len(fields))
	imageCols := map[string]int{} // 图片上传字段 → 列号，用于把图片直接嵌进单元格
	fieldBase := len(headers)
	for _, f := range fields {
		headers = append(headers, f.Label)
		fieldKeys = append(fieldKeys, f.Key)
		if f.Type == formfield.TypeImage {
			imageCols[f.Key] = fieldBase + len(fieldKeys)
		}
	}
	headers = append(headers, "核销状态", "核销人", "核销时间", "核销备注", "核销码", "记录状态", "作废人", "作废时间", "作废原因", "提交来源")

	title := "提交记录导出"
	if form != nil {
		title = form.Title + " - 提交记录"
	}

	file := excelize.NewFile()
	sheet := "提交记录"
	defaultSheet := file.GetSheetName(0)
	if _, err := file.NewSheet(sheet); err != nil {
		return nil, err
	}
	if defaultSheet != sheet {
		_ = file.DeleteSheet(defaultSheet)
	}

	// 标题行
	lastCol, _ := excelize.ColumnNumberToName(len(headers))
	_ = file.SetCellValue(sheet, "A1", title)
	_ = file.MergeCell(sheet, "A1", lastCol+"1")
	titleStyle, _ := file.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 16, Color: "1F2937"},
		Alignment: &excelize.Alignment{
			Horizontal: "center", Vertical: "center",
		},
	})
	_ = file.SetCellStyle(sheet, "A1", lastCol+"1", titleStyle)
	_ = file.SetRowHeight(sheet, 1, 34)

	// 表头
	headerStyle, _ := file.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true, Size: 11, Color: "FFFFFF"},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"2563EB"}},
		Alignment: &excelize.Alignment{
			Horizontal: "center", Vertical: "center", WrapText: true,
		},
		Border: thinBorder(),
	})
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		_ = file.SetCellValue(sheet, cell, h)
	}
	_ = file.SetCellStyle(sheet, "A2", lastCol+"2", headerStyle)
	_ = file.SetRowHeight(sheet, 2, 26)

	bodyStyle, _ := file.NewStyle(&excelize.Style{
		Font: &excelize.Font{Size: 10},
		Alignment: &excelize.Alignment{
			Vertical: "center", WrapText: true,
		},
		Border: thinBorder(),
	})

	// 列宽（必须在写图片之前设置，图片锚点按列宽换算）
	widths := map[int]float64{1: 6, 2: 20}
	for key := range imageCols {
		widths[imageCols[key]] = exportImgColumnW
	}
	for i := 1; i <= len(headers); i++ {
		name, _ := excelize.ColumnNumberToName(i)
		w, ok := widths[i]
		if !ok {
			w = 16
		}
		_ = file.SetColWidth(sheet, name, name, w)
	}

	imgBudget := exportImgBudget // 单次导出最多嵌入的图片总数
	for i, r := range rows {
		rowIdx := i + 3
		col := 1
		values := map[string]interface{}{}
		if len(fieldKeys) > 0 {
			values = decodeData(r.Data)
		}
		// 先按图片张数把行高撑开：excelize 用当前列宽 / 行高换算图片锚点，
		// 所以行高必须在 AddPicture 之前设置，否则图片会跨行或被挤到隔壁列。
		if lines := s.imageLinesInRow(values, imageCols); lines > 0 && imgBudget > 0 {
			_ = file.SetRowHeight(sheet, rowIdx, imageRowHeight(lines))
		}
		setCell := func(v string) {
			cell, _ := excelize.CoordinatesToCellName(col, rowIdx)
			_ = file.SetCellValue(sheet, cell, v)
			col++
		}
		setCell(fmt.Sprintf("%d", i+1))
		setCell(r.CreatedAt.Format("2006-01-02 15:04:05"))
		if form == nil {
			setCell(r.FormTitle)
			setCell(formTypeText(r.FormType))
		}
		levels := []string{r.DeptL1, r.DeptL2, r.DeptL3, r.DeptL4, r.DeptL5}
		for li := 0; li < maxLevel; li++ {
			if li < len(levels) {
				setCell(levels[li])
			} else {
				setCell("")
			}
		}
		setCell(strings.ReplaceAll(r.DeptNames, "/", " / "))
		setCell(r.EmployeeName)
		setCell(r.EmployeeNo)
		setCell(r.Mobile)
		setCell(r.StoreName)

		if len(fieldKeys) > 0 {
			for _, k := range fieldKeys {
				if _, isImg := imageCols[k]; isImg {
					if s.embedCellImages(file, sheet, rowIdx, col, values[k], &imgBudget) {
						col++ // 图片已嵌进单元格，不再写文本
						continue
					}
				}
				setCell(formatValue(values[k]))
			}
		}

		setCell(r.VerifyStatusText())
		setCell(r.VerifyByName)
		if r.VerifyAt != nil {
			setCell(r.VerifyAt.Format("2006-01-02 15:04:05"))
		} else {
			setCell("")
		}
		setCell(r.VerifyRemark)
		setCell(r.VerifyCode)
		setCell(r.StatusText())
		setCell(r.CancelByName)
		if r.CancelAt != nil {
			setCell(r.CancelAt.Format("2006-01-02 15:04:05"))
		} else {
			setCell("")
		}
		setCell(r.CancelReason)
		setCell(sourceText(r.Source))
		_ = file.SetCellStyle(sheet, "A"+fmt.Sprint(rowIdx), lastCol+fmt.Sprint(rowIdx), bodyStyle)
	}

	dataEnd := len(rows) + 2
	_ = file.SetPanes(sheet, &excelize.Panes{
		Freeze: true, YSplit: 2, TopLeftCell: "A3", ActivePane: "bottomLeft",
	})
	_ = file.AutoFilter(sheet, fmt.Sprintf("A2:%s%d", lastCol, dataEnd), nil)

	buf, err := file.WriteToBuffer()
	if err != nil {
		return nil, err
	}

	base := "提交记录"
	if form != nil {
		base = sanitizeFilename(form.Title)
	}
	filename := fmt.Sprintf("%s_%s.xlsx", base, time.Now().Format("20060102150405"))
	return &ExportResult{Data: buf.Bytes(), Filename: filename, Rows: len(rows)}, nil
}

func thinBorder() []excelize.Border {
	return []excelize.Border{
		{Type: "left", Color: "D0D7E2", Style: 1},
		{Type: "right", Color: "D0D7E2", Style: 1},
		{Type: "top", Color: "D0D7E2", Style: 1},
		{Type: "bottom", Color: "D0D7E2", Style: 1},
	}
}

func decodeData(raw model.JSONRaw) map[string]interface{} {
	out := map[string]interface{}{}
	if len(raw) == 0 {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func formatValue(v interface{}) string {
	switch t := v.(type) {
	case nil:
		return ""
	case string:
		return t
	case float64:
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return fmt.Sprintf("%g", t)
	case bool:
		if t {
			return "是"
		}
		return "否"
	case []interface{}:
		parts := make([]string, 0, len(t))
		for _, x := range t {
			parts = append(parts, formatValue(x))
		}
		return strings.Join(parts, "、")
	case []string:
		return strings.Join(t, "、")
	case map[string]interface{}:
		if name, ok := t["name"].(string); ok {
			return name
		}
		return fmt.Sprintf("%v", t)
	default:
		return fmt.Sprintf("%v", t)
	}
}

func formTypeText(t string) string {
	if t == model.FormTypeVerify {
		return "登记核销表"
	}
	return "信息收集表"
}

func sourceText(s string) string {
	switch s {
	case "wecom":
		return "企业微信"
	default:
		return "网页"
	}
}

func sanitizeFilename(name string) string {
	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_",
		"\"", "_", "<", "_", ">", "_", "|", "_", " ", "")
	out := replacer.Replace(strings.TrimSpace(name))
	if out == "" {
		return "提交记录"
	}
	if len([]rune(out)) > 40 {
		out = string([]rune(out)[:40])
	}
	return out
}

// FieldTypeLabel 暴露给 handler 补充字段类型名称。
func FieldTypeLabel(t string) string { return formfield.TypeLabel(t) }
