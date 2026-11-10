package service

import (
	"strings"

	"formcenter/internal/model"
	"github.com/xuri/excelize/v2"
)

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
