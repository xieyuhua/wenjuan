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
	formSvc *FormService
}

func NewExportService(repos *repository.Repos, cfg *config.Config, setting *SettingService, org *OrgService, formSvc *FormService) *ExportService {
	return &ExportService{repos: repos, cfg: cfg, setting: setting, org: org, formSvc: formSvc}
}

// ExportResult 导出结果
type ExportResult struct {
	Data     []byte
	Filename string
	Rows     int
}

// exportSheet 一个表单对应一张工作表（一个表单一个独立 sheet）
type exportSheet struct {
	form   *model.Form
	fields []model.FormField
	rows   []model.FormSubmission
}

// Export 后台导出提交记录为 xlsx；按表单拆分工作表（一个表单一个 sheet）。
func (s *ExportService) Export(emp *model.Employee, q dto.SubmissionQuery) (*ExportResult, error) {
	if !s.setting.Bool(SwitchExport, true) {
		return nil, apperr.Forbidden("导出功能已关闭")
	}

	filter := repository.SubmissionFilter{
		FormID: q.FormID, FormType: q.FormType, StoreID: q.StoreID,
		Status: q.Status, VerifyStatus: q.VerifyStatus, Keyword: q.Keyword,
	}
	// 与列表过滤保持一致：「待核销」里不该出现已作废记录（作废后 verify_status 仍是 pending）
	if q.Status == "" && strings.EqualFold(q.VerifyStatus, model.VerifyStatusPending) {
		filter.ExcludeCanceled = true
	}
	if q.Mine {
		if !s.setting.Bool(SwitchSelfView, true) {
			return nil, apperr.Forbidden("导出功能已关闭")
		}
		filter.EmployeeID = emp.ID
		// 与「我的提交记录」列表一致：表单关闭「员工可查看本人记录」时，导出也不应包含该表单记录
		if ids, err := s.selfViewFormIDs(); err == nil && ids != nil {
			filter.FormIDs = ids
		}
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

	// 表单字段列（表单维度展开；多表单导出时每个表单用自己的字段定义）
	var formsByID map[uint64]*model.Form
	if q.FormID > 0 {
		form, err := s.repos.Form.FindByID(q.FormID)
		if err != nil {
			return nil, apperr.NotFound("表单不存在")
		}
		if !form.AllowExport && !emp.IsAdminLike() {
			return nil, apperr.Forbidden("该表单未开放导出")
		}
		formsByID = map[uint64]*model.Form{form.ID: form}
	}

	rows, err := s.repos.Submission.ListAll(filter, s.cfg.Export.MaxRows)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, apperr.BadRequest("没有符合条件的记录可导出")
	}

	sheets := s.groupByForm(rows, formsByID)
	file := s.buildWorkbook(sheets)

	return s.writeWorkbook(file, "提交记录", len(rows))
}

// FormRecords 员工端「表单提交记录」：查看某个表单的全部提交记录（需有该表单的导出权限）。
func (s *ExportService) FormRecords(emp *model.Employee, q dto.FormRecordsQuery) ([]model.FormSubmission, int64, error) {
	if !s.setting.Bool(SwitchExport, true) {
		return nil, 0, apperr.Forbidden("导出功能已关闭")
	}
	if q.FormID == 0 {
		return nil, 0, apperr.BadRequest("请选择表单")
	}
	form, err := s.repos.Form.FindByID(q.FormID)
	if err != nil {
		return nil, 0, apperr.NotFound("表单不存在")
	}
	// 先校验表单本身对该员工可见（部门范围），再校验记录导出权限
	if err := s.formSvc.CheckRecordExportAccess(form, emp); err != nil {
		return nil, 0, err
	}
	q.Normalize()
	list, total, err := s.repos.Submission.List(repository.SubmissionFilter{
		FormID: q.FormID, Page: q.Page, PageSize: q.PageSize,
	}, 0)
	if err != nil {
		return nil, 0, err
	}
	if list == nil {
		list = []model.FormSubmission{}
	}
	return list, total, nil
}

// ExportableForms 员工端当前可查看 / 导出记录的表单列表。
func (s *ExportService) ExportableForms(emp *model.Employee) ([]dto.ExportableFormOption, error) {
	if !s.setting.Bool(SwitchExport, true) {
		return []dto.ExportableFormOption{}, nil
	}
	forms, err := s.repos.Form.ListEnabled()
	if err != nil {
		return nil, err
	}
	counts, _ := s.repos.Submission.CountByForm(0)
	out := make([]dto.ExportableFormOption, 0, len(forms))
	for i := range forms {
		f := &forms[i]
		// 表单本身不在员工可见范围（部门）时不列出
		if err := s.formSvc.CheckRecordExportAccess(f, emp); err != nil {
			continue
		}
		out = append(out, dto.ExportableFormOption{
			ID: f.ID, Title: f.Title, Type: f.Type, SubmissionCount: counts[f.ID],
		})
	}
	return out, nil
}

// selfViewFormIDs 与「我的提交记录」一致：返回允许员工查看本人记录的表单 ID；
// 全部表单都允许时返回 nil（表示不做 FormID 限制）。
func (s *ExportService) selfViewFormIDs() ([]uint64, error) {
	forms, err := s.repos.Form.ListAll()
	if err != nil {
		return nil, err
	}
	ids := make([]uint64, 0, len(forms))
	for i := range forms {
		if forms[i].AllowSelfView {
			ids = append(ids, forms[i].ID)
		}
	}
	if len(ids) == len(forms) {
		return nil, nil
	}
	return ids, nil
}

// ExportFormRecords 员工端导出：指定表单导出该表单记录；不指定则导出全部可导出表单（每个表单一个 Sheet）。
func (s *ExportService) ExportFormRecords(emp *model.Employee, q dto.FormRecordsExportQuery) (*ExportResult, error) {
	if !s.setting.Bool(SwitchExport, true) {
		return nil, apperr.Forbidden("导出功能已关闭")
	}

	forms := make([]*model.Form, 0, 8)
	if q.FormID > 0 {
		form, err := s.repos.Form.FindByID(q.FormID)
		if err != nil {
			return nil, apperr.NotFound("表单不存在")
		}
		if err := s.formSvc.CheckRecordExportAccess(form, emp); err != nil {
			return nil, err
		}
		forms = append(forms, form)
	} else {
		list, err := s.repos.Form.ListEnabled()
		if err != nil {
			return nil, err
		}
		for i := range list {
			if s.formSvc.RecordExportAllowed(&list[i], emp) {
				forms = append(forms, &list[i])
			}
		}
		if len(forms) == 0 {
			return nil, apperr.Forbidden("暂无可导出的表单，请联系管理员开通")
		}
	}

	formsByID := make(map[uint64]*model.Form, len(forms))
	for _, f := range forms {
		formsByID[f.ID] = f
	}

	// 逐个表单查询，剩余行数预算递减，避免「先全量再过滤」在超过上限时漏掉有权限表单的记录
	rows := make([]model.FormSubmission, 0, 64)
	remaining := s.cfg.Export.MaxRows
	for _, f := range forms {
		if remaining <= 0 {
			break
		}
		part, err := s.repos.Submission.ListAll(repository.SubmissionFilter{FormID: f.ID}, remaining)
		if err != nil {
			return nil, err
		}
		if len(part) == 0 {
			continue
		}
		rows = append(rows, part...)
		remaining -= len(part)
	}
	if len(rows) == 0 {
		return nil, apperr.BadRequest("没有符合条件的记录可导出")
	}

	title := "我的提交记录"
	if q.FormID > 0 && formsByID[q.FormID] != nil {
		title = formsByID[q.FormID].Title
	}
	return s.writeWorkbook(s.buildWorkbook(s.groupByForm(rows, formsByID)), title, len(rows))
}

func (s *ExportService) writeWorkbook(file *excelize.File, base string, rowCount int) (*ExportResult, error) {
	buf, err := file.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	filename := fmt.Sprintf("%s_%s.xlsx", sanitizeFilename(base), time.Now().Format("20060102150405"))
	return &ExportResult{Data: buf.Bytes(), Filename: filename, Rows: rowCount}, nil
}

// groupByForm 把记录按表单分组，表单定义缺失（已删除）时退回用记录里的表单标题。
func (s *ExportService) groupByForm(rows []model.FormSubmission, formsByID map[uint64]*model.Form) []*exportSheet {
	sheets := make([]*exportSheet, 0, 4)
	byForm := make(map[uint64]*exportSheet, 4)
	for i := range rows {
		r := &rows[i]
		sheet, ok := byForm[r.FormID]
		if !ok {
			form := formsByID[r.FormID]
			if form == nil {
				form, _ = s.repos.Form.FindByID(r.FormID)
			}
			sheet = &exportSheet{form: form}
			if form != nil {
				sheet.fields, _ = form.ParseFields()
			}
			byForm[r.FormID] = sheet
			sheets = append(sheets, sheet)
		}
		sheet.rows = append(sheet.rows, *r)
	}
	return sheets
}

// buildWorkbook 组装整个工作簿：一个表单一个 sheet。
func (s *ExportService) buildWorkbook(sheets []*exportSheet) *excelize.File {
	file := excelize.NewFile()
	for i, sh := range sheets {
		name := s.sheetName(file, sh, i)
		_, _ = file.NewSheet(name)
		s.fillSheet(file, name, sh)
	}
	// 删除默认的空 Sheet1（sheetName 不会生成 Sheet1，可安全删除）
	if idx, _ := file.GetSheetIndex("Sheet1"); idx >= 0 && len(sheets) > 0 {
		_ = file.DeleteSheet("Sheet1")
	}
	if len(sheets) > 0 {
		file.SetActiveSheet(0)
	}
	return file
}

// sheetBaseName 表单对应的 sheet 名称（不含去重后缀）。
func (s *ExportService) sheetBaseName(sh *exportSheet, idx int) string {
	if sh.form != nil && strings.TrimSpace(sh.form.Title) != "" {
		return sh.form.Title
	}
	if len(sh.rows) > 0 && strings.TrimSpace(sh.rows[0].FormTitle) != "" {
		return sh.rows[0].FormTitle
	}
	return fmt.Sprintf("表单%d", idx+1)
}

// sheetName 生成合法且不重复的工作表名（Excel 限制 31 字符，禁止 \ / ? * [ ] :）。
func (s *ExportService) sheetName(file *excelize.File, sh *exportSheet, idx int) string {
	base := sanitizeSheetName(s.sheetBaseName(sh, idx))
	if base == "" {
		base = fmt.Sprintf("表单%d", idx+1)
	}
	name := base
	for i := 2; ; i++ {
		if idx, _ := file.GetSheetIndex(name); idx < 0 && !strings.EqualFold(name, "Sheet1") {
			return name
		}
		suffix := fmt.Sprintf("_%d", i)
		runes := []rune(base)
		max := 31 - len([]rune(suffix))
		if len(runes) > max {
			runes = runes[:max]
		}
		name = string(runes) + suffix
	}
}

// fillSheet 写入单个表单的工作表：标题行 + 表头 + 数据 + 图片嵌入。
func (s *ExportService) fillSheet(file *excelize.File, sheet string, sh *exportSheet) {
	form := sh.form
	fields := sh.fields
	rows := sh.rows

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
	headers = append(headers, "1级部门")
	for i := 2; i <= maxLevel; i++ {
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
	} else if len(rows) > 0 {
		title = rows[0].FormTitle + " - 提交记录"
	}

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

// sanitizeSheetName 工作表命名规则：去掉 Excel 不允许的字符，最多 31 字符。
func sanitizeSheetName(name string) string {
	replacer := strings.NewReplacer("/", "_", "\\", "_", ":", "_", "*", "_", "?", "_",
		"[", "_", "]", "_", "\"", "_")
	out := strings.TrimSpace(replacer.Replace(strings.TrimSpace(name)))
	if len([]rune(out)) > 31 {
		out = string([]rune(out)[:31])
	}
	return out
}

// FieldTypeLabel 暴露给 handler 补充字段类型名称。
func FieldTypeLabel(t string) string { return formfield.TypeLabel(t) }
