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

// SheetShift 排班导入 / 导出使用的 Sheet 名
const SheetShift = "排班"

// shiftSheetHeaders 排班表格表头（导入与导出同构，导出的表可以直接回导）
var shiftSheetHeaders = []string{"门店编码", "门店名称（可空）", "日期", "开始时间", "结束时间", "名额", "状态", "备注"}

// shiftSheetWidths 列宽
var shiftSheetWidths = []float64{16, 24, 14, 12, 12, 10, 10, 30}

// shiftExportHeaders 导出时多带「已预约 / 剩余」两列，回导时会按表头名取值，多余的列不影响
var shiftExportHeaders = []string{"门店编码", "门店名称（可空）", "日期", "开始时间", "结束时间", "名额", "状态", "备注", "已预约", "剩余"}

// shiftSampleRows 模板示例行：门店编码写 SAMPLE，导入时整行跳过。
func shiftSampleRows() [][]string {
	d1 := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	d2 := time.Now().AddDate(0, 0, 2).Format("2006-01-02")
	return [][]string{
		{"SAMPLE", "示例门店（这一行不会导入）", d1, "09:00", "10:00", "20", "启用", "上午场，名额 20"},
		{"SAMPLE", "示例门店（这一行不会导入）", d1, "14:00", "16:00", "0", "启用", "名额写 0 表示不限人数"},
		{"SAMPLE", "示例门店（这一行不会导入）", d2, "19:00", "20:30", "10", "停用", "停用后员工端不展示"},
	}
}

// ---------- 模板 ----------

// ShiftTemplate 生成排班导入模板（一个「排班」Sheet + 示例行）
func (s *BookingService) ShiftTemplate() ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	first := f.GetSheetName(0)
	if err := setupSheet(f, first, SheetShift, shiftSheetHeaders, shiftSheetWidths, shiftSampleRows()); err != nil {
		return nil, err
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// ---------- 导入 ----------

// ImportShifts 解析排班表格并入库（已存在的同门店同日同时段视为「未变化」，不覆盖已预约数）
func (s *BookingService) ImportShifts(rd io.Reader) (*dto.ShiftImportResult, error) {
	start := time.Now()
	f, err := excelize.OpenReader(rd)
	if err != nil {
		return nil, apperr.BadRequest("文件解析失败，请上传 .xlsx 模板：%s", err.Error())
	}
	defer f.Close()

	sd, err := readSheet(f, SheetShift)
	if err != nil {
		return nil, err
	}
	if sd == nil {
		// 兼容只有一个 Sheet 且被改名的文件
		name := f.GetSheetName(0)
		sd, err = readSheet(f, name)
		if err != nil {
			return nil, err
		}
	}
	if sd == nil || len(sd.rows) == 0 {
		return nil, apperr.BadRequest("文件里没有可导入的数据行，请下载模板后按表头填写")
	}
	if _, ok := sd.header["门店编码"]; !ok {
		return nil, apperr.BadRequest("缺少「门店编码」列，请下载最新模板")
	}

	res := &dto.ShiftImportResult{Errors: []dto.ShiftImportRow{}}
	for _, row := range sd.rows {
		code := row.get(sd.header, "门店编码")
		name := row.get(sd.header, "门店名称（可空）")
		date := row.get(sd.header, "日期")
		startTime := row.get(sd.header, "开始时间")
		endTime := row.get(sd.header, "结束时间")
		if code == "" && name == "" && date == "" && startTime == "" && endTime == "" {
			continue
		}
		if strings.EqualFold(code, "SAMPLE") {
			continue // 模板示例行
		}
		if res.Total >= 2000 {
			return nil, apperr.BadRequest("单次最多导入 2000 行排班，请拆分文件")
		}
		res.Total++

		fail := func(msg string) {
			res.Failed++
			res.Errors = append(res.Errors, dto.ShiftImportRow{
				Row: row.num, StoreCode: code, Date: date,
				Slot: strings.TrimSpace(startTime) + "-" + strings.TrimSpace(endTime), Message: msg,
			})
		}

		st, serr := s.lookupStoreBySheet(code, name)
		if serr != nil {
			fail(serr.Error())
			continue
		}
		day, derr := normalizeShiftDate(date)
		if derr != nil {
			fail(derr.Error())
			continue
		}
		st1, terr := normalizeShiftClock(startTime)
		if terr != nil {
			fail("开始时间" + terr.Error())
			continue
		}
		et1, terr := normalizeShiftClock(endTime)
		if terr != nil {
			fail("结束时间" + terr.Error())
			continue
		}
		if st1 >= et1 {
			fail("结束时间必须晚于开始时间")
			continue
		}
		capText := row.get(sd.header, "名额")
		capacity := 0
		if capText != "" {
			v, cerr := strconv.Atoi(capText)
			if cerr != nil || v < 0 || v > 999 {
				fail("名额应为 0~999 的整数（0 表示不限人数）")
				continue
			}
			capacity = v
		}
		status := parseStatus(row.get(sd.header, "状态"))
		remark := row.get(sd.header, "备注")

		if exist, _ := s.repos.Booking.FindShiftBySlot(st.ID, day, st1, et1); exist != nil {
			res.Unchanged++
			continue
		}
		sh := &model.BookingShift{
			StoreID:   st.ID,
			StoreCode: st.Code,
			StoreName: st.Name,
			ShiftDate: day,
			StartTime: st1,
			EndTime:   et1,
			Capacity:  capacity,
			Status:    status,
			Remark:    remark,
		}
		if cerr := s.repos.Booking.CreateShift(sh); cerr != nil {
			fail("写入失败：" + cerr.Error())
			continue
		}
		res.Created++
	}
	res.DurationMs = time.Since(start).Milliseconds()
	return res, nil
}

// lookupStoreBySheet 按门店编码找门店；编码列为空时才退化按门店名称匹配。
// 编码写了但查不到属于填写错误，直接报错（避免把小写错/错编码的门店悄悄落到别的门店上）。
func (s *BookingService) lookupStoreBySheet(code, name string) (*model.Store, error) {
	code = strings.TrimSpace(code)
	name = strings.TrimSpace(name)
	if code != "" {
		st, err := s.repos.Store.FindByCode(code)
		if err == nil && st != nil {
			return st, nil
		}
		return nil, fmt.Errorf("门店编码 %s 不存在，请先在「门店管理」里维护", code)
	}
	if name != "" {
		if st, err := s.repos.Store.FindByName(name); err == nil && st != nil {
			return st, nil
		}
		return nil, fmt.Errorf("门店名称「%s」不存在，请填写门店编码", name)
	}
	return nil, fmt.Errorf("门店编码不能为空")
}

// normalizeShiftDate 归一日期：支持 2026-11-10 / 2026/11/10 / 20261110 / Excel 序列号
func normalizeShiftDate(v string) (string, error) {
	s := strings.TrimSpace(v)
	if s == "" {
		return "", fmt.Errorf("日期不能为空")
	}
	s = strings.NewReplacer("/", "-", ".", "-", "年", "-", "月", "-", "日", "").Replace(s)
	s = strings.Trim(s, "-")
	// 先按常见日期写法解析，避免 20261110 / 2026-11-10 被误当成 Excel 序列号
	for _, layout := range []string{"2006-01-02", "2006-1-2", "20060102"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t.Format("2006-01-02"), nil
		}
	}
	// 仍为纯数字时只接受 Excel 日期序列号的有效区间（约 1954-2119 年）；
	// 超出区间（如 20261110）按格式错误处理，避免写入公元数万年的错误日期。
	if fv, err := strconv.ParseFloat(s, 64); err == nil && fv >= 20000 && fv <= 80000 {
		base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
		return base.AddDate(0, 0, int(fv)).Format("2006-01-02"), nil
	}
	return "", fmt.Errorf("日期 %s 格式应为 2026-11-10", v)
}

// normalizeShiftClock 归一时间：09:00 / 9:00 / 9：00 / 0900 / 9 → HH:MM
func normalizeShiftClock(v string) (string, error) {
	s := strings.TrimSpace(v)
	s = strings.ReplaceAll(s, "：", ":")
	s = strings.ReplaceAll(s, " ", "")
	if s == "" {
		return "", fmt.Errorf("不能为空")
	}
	var hh, mm int
	var err error
	if strings.Contains(s, ":") {
		parts := strings.Split(s, ":")
		if len(parts) < 2 {
			return "", fmt.Errorf(" %s 格式应为 09:00", v)
		}
		hh, err = strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			return "", fmt.Errorf(" %s 格式应为 09:00", v)
		}
		mm, err = strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return "", fmt.Errorf(" %s 格式应为 09:00", v)
		}
	} else if len(s) == 4 {
		hh, err = strconv.Atoi(s[:2])
		if err != nil {
			return "", fmt.Errorf(" %s 格式应为 09:00", v)
		}
		mm, err = strconv.Atoi(s[2:])
		if err != nil {
			return "", fmt.Errorf(" %s 格式应为 09:00", v)
		}
	} else {
		hh, err = strconv.Atoi(s)
		if err != nil {
			return "", fmt.Errorf(" %s 格式应为 09:00", v)
		}
	}
	if hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return "", fmt.Errorf(" %s 不是有效时间", v)
	}
	return fmt.Sprintf("%02d:%02d", hh, mm), nil
}

// ---------- 导出 ----------

// ExportShifts 导出排班表格（按当前筛选条件，最多 5000 行；表头与导入模板同构，可直接回导）
func (s *BookingService) ExportShifts(q dto.BookingShiftQuery) ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	first := f.GetSheetName(0)
	if err := setupSheet(f, first, SheetShift, shiftExportHeaders, append(shiftSheetWidths, 10, 10), nil); err != nil {
		return nil, err
	}
	filter := repository.BookingShiftFilter{
		StoreID:  q.StoreID,
		Date:     strings.TrimSpace(q.Date),
		DateFrom: strings.TrimSpace(q.DateFrom),
		DateTo:   strings.TrimSpace(q.DateTo),
		Status:   q.Status,
		Page:     1,
		PageSize: 5000,
	}
	list, _, err := s.repos.Booking.Shifts(filter)
	if err != nil {
		return nil, err
	}
	for i, sh := range list {
		remain := "不限"
		if sh.Remain() >= 0 {
			remain = strconv.Itoa(sh.Remain())
		}
		writeRow(f, SheetShift, i+2, []string{
			sh.StoreCode, sh.StoreName, sh.ShiftDate, sh.StartTime, sh.EndTime,
			strconv.Itoa(sh.Capacity), statusText(sh.Status), sh.Remark,
			strconv.Itoa(sh.Booked), remain,
		}, 0)
	}
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
