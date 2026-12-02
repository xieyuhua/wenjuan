package service

import (
	"fmt"
	"math/rand"
	"strings"
	"time"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/repository"
)

// BookingService 门店预约与排班（插件 booking）
type BookingService struct {
	repos   *repository.Repos
	setting *SettingService
}

func NewBookingService(repos *repository.Repos, setting *SettingService) *BookingService {
	return &BookingService{repos: repos, setting: setting}
}

// BookingOrderView 移动端预约记录（附带当前登录人的操作权限）
type BookingOrderView struct {
	model.BookingOrder
	CanCheckin    bool   `json:"canCheckin"`
	CheckinReason string `json:"checkinReason"`
	CanCancel     bool   `json:"canCancel"`
	StatusLabel   string `json:"statusLabel"`
}

const (
	bookingDateLayout = "2006-01-02"
	bookingTimeLayout = "15:04"
)

// ---------- 工具 ----------

func today() string { return time.Now().Format(bookingDateLayout) }

func parseBookingDate(v string) (time.Time, error) {
	return time.ParseInLocation(bookingDateLayout, strings.TrimSpace(v), time.Local)
}

func parseBookingTime(v string) (time.Time, error) {
	return time.ParseInLocation(bookingTimeLayout, strings.TrimSpace(v), time.Local)
}

// bookingCode 预约号：YY + 日期 + 5 位随机
func bookingCode() string {
	return fmt.Sprintf("YY%s%05d", time.Now().Format("060102"), rand.Intn(100000))
}

// normalizeShiftReq 校验并归一化排班入参
func (s *BookingService) normalizeShiftReq(req *dto.BookingShiftReq) error {
	req.ShiftDate = strings.TrimSpace(req.ShiftDate)
	req.StartTime = strings.TrimSpace(req.StartTime)
	req.EndTime = strings.TrimSpace(req.EndTime)
	if _, err := parseBookingDate(req.ShiftDate); err != nil {
		return apperr.BadRequest("日期格式应为 2026-11-10")
	}
	st, err := parseBookingTime(req.StartTime)
	if err != nil {
		return apperr.BadRequest("开始时间格式应为 09:00")
	}
	et, err := parseBookingTime(req.EndTime)
	if err != nil {
		return apperr.BadRequest("结束时间格式应为 10:00")
	}
	if !et.After(st) {
		return apperr.BadRequest("结束时间必须晚于开始时间")
	}
	if req.Capacity < 0 {
		return apperr.BadRequest("可预约人数不能为负数，0 表示不限")
	}
	if req.Capacity > 999 {
		return apperr.BadRequest("可预约人数最多 999 人")
	}
	if req.StoreID == 0 {
		return apperr.BadRequest("请选择门店")
	}
	return nil
}

// shiftBookable 时段是否仍可预约（未过期）
func shiftBookable(sh *model.BookingShift) error {
	now := time.Now()
	d, err := parseBookingDate(sh.ShiftDate)
	if err != nil {
		return apperr.BadRequest("排班日期异常")
	}
	if d.Format(bookingDateLayout) < now.Format(bookingDateLayout) {
		return apperr.BadRequest("该时段已过期，无法预约")
	}
	if d.Format(bookingDateLayout) == now.Format(bookingDateLayout) {
		et, err := parseBookingTime(sh.EndTime)
		if err != nil {
			return apperr.BadRequest("排班时间异常")
		}
		cur := now.Hour()*60 + now.Minute()
		if et.Hour()*60+et.Minute() <= cur {
			return apperr.BadRequest("该时段已结束，无法预约")
		}
	}
	return nil
}

// ---------- 员工端 ----------

// Stores 员工端可选门店（启用）
func (s *BookingService) Stores() ([]dto.BookingStoreView, error) {
	list, err := s.repos.Store.Search("", 200)
	if err != nil {
		return nil, err
	}
	out := make([]dto.BookingStoreView, 0, len(list))
	for _, st := range list {
		out = append(out, dto.BookingStoreView{ID: st.ID, Code: st.Code, Name: st.Name, City: st.City})
	}
	return out, nil
}

// ShiftsOnDate 某门店某天的可预约时段
func (s *BookingService) ShiftsOnDate(storeID uint64, date string) ([]model.BookingShift, error) {
	date = strings.TrimSpace(date)
	if date == "" {
		date = today()
	}
	if _, err := parseBookingDate(date); err != nil {
		return nil, apperr.BadRequest("日期格式应为 2026-11-10")
	}
	list, err := s.repos.Booking.ShiftsOnDate(storeID, date)
	if list == nil {
		list = []model.BookingShift{}
	}
	if err != nil {
		return nil, err
	}
	out := make([]model.BookingShift, 0, len(list))
	for _, sh := range list {
		if shiftBookable(&sh) != nil {
			continue
		}
		if sh.Remain() == 0 {
			continue
		}
		out = append(out, sh)
	}
	return out, nil
}

// MyOrders 我的预约
func (s *BookingService) MyOrders(emp *model.Employee, q dto.BookingOrderQuery) ([]model.BookingOrder, int64, error) {
	q.Normalize()
	f := repository.BookingOrderFilter{
		EmployeeID: emp.ID, Status: strings.TrimSpace(q.Status),
		Page: q.Page, PageSize: q.PageSize,
	}
	list, total, err := s.repos.Booking.Orders(f)
	if list == nil {
		list = []model.BookingOrder{}
	}
	return list, total, err
}

// ScopeOrders 移动端「预约记录」：按 switch.booking_view 收敛可见范围。
// self 只看自己的；store 看自己的 + 同门店（按当前人 store_id 匹配）。
func (s *BookingService) ScopeOrders(emp *model.Employee, q dto.BookingOrderQuery) ([]model.BookingOrder, int64, error) {
	q.Normalize()
	f := repository.BookingOrderFilter{
		Status: strings.TrimSpace(q.Status),
		Page:   q.Page, PageSize: q.PageSize,
	}
	if s.setting.BookingViewMode() == BookingViewStore && emp.StoreID > 0 {
		f.StoreID = emp.StoreID
	} else {
		f.EmployeeID = emp.ID
	}
	list, total, err := s.repos.Booking.Orders(f)
	if list == nil {
		list = []model.BookingOrder{}
	}
	return list, total, err
}

// DecorateOrders 给预约记录附加「当前登录人能否操作」的字段，供移动端直接渲染按钮。
func (s *BookingService) DecorateOrders(emp *model.Employee, list []model.BookingOrder) []BookingOrderView {
	out := make([]BookingOrderView, 0, len(list))
	for i := range list {
		o := list[i]
		ok, reason := s.CanCheckin(emp, &o)
		out = append(out, BookingOrderView{
			BookingOrder:  o,
			CanCheckin:    ok,
			CheckinReason: reason,
			CanCancel:     o.EmployeeID == emp.ID && !o.IsCanceled() && o.Status != model.BookingStatusDone,
			StatusLabel:   o.StatusText(),
		})
	}
	return out
}

// CanCheckin 当前登录人能否对该预约「确认到店」。
// 判定顺序：功能开关 → 预约状态 / 日期 → 后台账号放行 → 档位（本人 / 同门店员工 / 仅后台）。
func (s *BookingService) CanCheckin(emp *model.Employee, o *model.BookingOrder) (bool, string) {
	if !s.setting.BookingCheckinEnabled() {
		return false, "移动端确认到店已关闭，请由门店工作人员在后台操作"
	}
	if o.IsCanceled() {
		return false, "该预约已取消"
	}
	if o.Status == model.BookingStatusDone {
		return false, "该预约已完成到店"
	}
	if strings.TrimSpace(o.ShiftDate) != "" && o.ShiftDate < today() {
		return false, "该预约日期（" + o.ShiftDate + "）已过，无法确认到店"
	}
	if emp.IsAdminLike() {
		return true, ""
	}
	switch s.setting.BookingConfirmMode() {
	case BookingConfirmAdmin:
		return false, "到店确认仅限后台操作，请联系门店工作人员"
	case BookingConfirmStore:
		if o.EmployeeID == emp.ID {
			return true, ""
		}
		if emp.StoreID > 0 && emp.StoreID == o.StoreID {
			return true, ""
		}
		return false, "仅本门店员工或预约人本人可以确认到店"
	default:
		if o.EmployeeID == emp.ID {
			return true, ""
		}
		return false, "仅预约人本人可以确认到店"
	}
}

// canViewOrder 当前登录人能否查看该预约（本人 / 同门店员工（查看范围为 store 时）/ 后台账号）。
func (s *BookingService) canViewOrder(emp *model.Employee, o *model.BookingOrder) bool {
	if emp == nil || o == nil {
		return false
	}
	if emp.IsAdminLike() {
		return true
	}
	if o.EmployeeID == emp.ID {
		return true
	}
	if s.setting.BookingViewMode() == BookingViewStore && emp.StoreID > 0 && emp.StoreID == o.StoreID {
		return true
	}
	return false
}

// Checkin 移动端确认到店（booked / confirmed → done）。
func (s *BookingService) Checkin(emp *model.Employee, id uint64) (*model.BookingOrder, error) {
	o, err := s.repos.Booking.FindOrder(id)
	if err != nil {
		return nil, apperr.NotFound("预约记录不存在")
	}
	// 已完成订单：幂等返回前先校验查看权限，避免任何登录员工遍历 id 读取他人预约信息
	if o.Status == model.BookingStatusDone {
		ok, reason := s.CanCheckin(emp, o)
		if !ok && !s.canViewOrder(emp, o) {
			return nil, apperr.Forbidden("%s", reason)
		}
		return o, nil
	}
	ok, reason := s.CanCheckin(emp, o)
	if !ok {
		if o.IsCanceled() {
			return nil, apperr.Conflict("该预约已取消，无法确认到店")
		}
		return nil, apperr.Forbidden("%s", reason)
	}
	o.Status = model.BookingStatusDone
	o.OperatorName = emp.Name
	if err := s.repos.Booking.SaveOrder(o); err != nil {
		return nil, apperr.Internal("确认到店失败，请稍后再试")
	}
	return o, nil
}

// Book 员工提交预约
func (s *BookingService) Book(emp *model.Employee, req dto.BookingCreateReq) (*model.BookingOrder, error) {
	sh, err := s.repos.Booking.FindShift(req.ShiftID)
	if err != nil {
		return nil, apperr.NotFound("该时段不存在或已下架")
	}
	if !sh.IsEnabled() {
		return nil, apperr.BadRequest("该时段已关闭预约")
	}
	if err := shiftBookable(sh); err != nil {
		return nil, err
	}
	if _, err := s.repos.Booking.ActiveOrder(sh.ID, emp.ID); err == nil {
		return nil, apperr.Conflict("你已预约该时段，请勿重复提交")
	}
	ok, err := s.repos.Booking.ReserveShift(sh.ID)
	if err != nil {
		return nil, apperr.Internal("预约失败，请稍后再试")
	}
	if !ok {
		return nil, apperr.Conflict("该时段名额已满，请选择其他时段")
	}
	order := &model.BookingOrder{
		Source:  model.BookingSourceEmployee,
		ShiftID: sh.ID, StoreID: sh.StoreID, StoreCode: sh.StoreCode, StoreName: sh.StoreName,
		ShiftDate: sh.ShiftDate, StartTime: sh.StartTime, EndTime: sh.EndTime,
		EmployeeID: emp.ID, EmployeeName: emp.Name, EmployeeNo: empNoOf(*emp), Mobile: emp.Mobile,
		Status: model.BookingStatusBooked, Remark: strings.TrimSpace(req.Remark),
	}
	created := false
	for i := 0; i < 5; i++ {
		order.Code = bookingCode()
		if err := s.repos.Booking.CreateOrder(order); err == nil {
			created = true
			break
		}
	}
	if !created {
		_ = s.repos.Booking.ReleaseShift(sh.ID)
		return nil, apperr.Internal("预约失败，请稍后再试")
	}
	return order, nil
}

// CancelMine 员工取消自己的预约
func (s *BookingService) CancelMine(emp *model.Employee, id uint64, reason string) (*model.BookingOrder, error) {
	o, err := s.repos.Booking.FindOrder(id)
	if err != nil {
		return nil, apperr.NotFound("预约记录不存在")
	}
	if o.EmployeeID != emp.ID {
		return nil, apperr.Forbidden("只能取消自己的预约")
	}
	if err := s.cancelOrder(o, emp.Name, reason); err != nil {
		return nil, err
	}
	return o, nil
}

// cancelOrder 取消预约并释放名额
func (s *BookingService) cancelOrder(o *model.BookingOrder, operator, reason string) error {
	if o.Status == model.BookingStatusCanceled {
		return apperr.Conflict("该预约已取消")
	}
	if o.Status == model.BookingStatusDone {
		return apperr.Conflict("已完成的预约无法取消")
	}
	now := time.Now()
	reason = strings.TrimSpace(reason)
	if reason == "" {
		reason = "未填写取消原因"
	}
	o.Status = model.BookingStatusCanceled
	o.CancelAt = &now
	o.CancelReason = reason
	o.OperatorName = operator
	if err := s.repos.Booking.SaveOrder(o); err != nil {
		return apperr.Internal("取消失败，请稍后再试")
	}
	_ = s.repos.Booking.ReleaseShift(o.ShiftID)
	return nil
}

// ---------- 后台：排班 ----------

// AdminShifts 排班列表
func (s *BookingService) AdminShifts(q dto.BookingShiftQuery) ([]model.BookingShift, int64, error) {
	q.Normalize()
	f := repository.BookingShiftFilter{
		StoreID: q.StoreID, Date: strings.TrimSpace(q.Date),
		DateFrom: strings.TrimSpace(q.DateFrom), DateTo: strings.TrimSpace(q.DateTo),
		Status: q.Status, Page: q.Page, PageSize: q.PageSize,
	}
	list, total, err := s.repos.Booking.Shifts(f)
	if list == nil {
		list = []model.BookingShift{}
	}
	return list, total, err
}

func (s *BookingService) storeOf(id uint64) (*model.Store, error) {
	st, err := s.repos.Store.FindByID(id)
	if err != nil {
		return nil, apperr.BadRequest("门店不存在")
	}
	return st, nil
}

// CreateShift 新增排班
func (s *BookingService) CreateShift(req dto.BookingShiftReq) (*model.BookingShift, error) {
	if err := s.normalizeShiftReq(&req); err != nil {
		return nil, err
	}
	st, err := s.storeOf(req.StoreID)
	if err != nil {
		return nil, err
	}
	if _, err := s.repos.Booking.FindShiftBySlot(st.ID, req.ShiftDate, req.StartTime, req.EndTime); err == nil {
		return nil, apperr.Conflict("该门店当天已存在相同时段")
	}
	status := int8(model.StatusEnabled)
	if req.Status != nil {
		status = *req.Status
	}
	sh := &model.BookingShift{
		StoreID: st.ID, StoreCode: st.Code, StoreName: st.Name,
		ShiftDate: req.ShiftDate, StartTime: req.StartTime, EndTime: req.EndTime,
		Capacity: req.Capacity, Status: status, Remark: strings.TrimSpace(req.Remark),
	}
	if err := s.repos.Booking.CreateShift(sh); err != nil {
		return nil, apperr.Internal("新增排班失败")
	}
	return sh, nil
}

// UpdateShift 编辑排班
func (s *BookingService) UpdateShift(id uint64, req dto.BookingShiftReq) (*model.BookingShift, error) {
	sh, err := s.repos.Booking.FindShift(id)
	if err != nil {
		return nil, apperr.NotFound("排班不存在")
	}
	if err := s.normalizeShiftReq(&req); err != nil {
		return nil, err
	}
	st, err := s.storeOf(req.StoreID)
	if err != nil {
		return nil, err
	}
	if req.Capacity > 0 && req.Capacity < sh.Booked {
		return nil, apperr.BadRequest("可预约人数不能小于已预约人数（%d）", sh.Booked)
	}
	if dup, err := s.repos.Booking.FindShiftBySlot(st.ID, req.ShiftDate, req.StartTime, req.EndTime); err == nil && dup.ID != sh.ID {
		return nil, apperr.Conflict("该门店当天已存在相同时段")
	}
	sh.StoreID, sh.StoreCode, sh.StoreName = st.ID, st.Code, st.Name
	sh.ShiftDate, sh.StartTime, sh.EndTime = req.ShiftDate, req.StartTime, req.EndTime
	sh.Capacity = req.Capacity
	sh.Remark = strings.TrimSpace(req.Remark)
	if req.Status != nil {
		sh.Status = *req.Status
	}
	if err := s.repos.Booking.SaveShift(sh); err != nil {
		return nil, apperr.Internal("保存排班失败")
	}
	return sh, nil
}

// DeleteShift 删除排班（有预约时拒绝）
func (s *BookingService) DeleteShift(id uint64) error {
	sh, err := s.repos.Booking.FindShift(id)
	if err != nil {
		return apperr.NotFound("排班不存在")
	}
	if n, _ := s.repos.Booking.CountActiveOrders(sh.ID); n > 0 {
		return apperr.Conflict("该时段已有 %d 条预约，不能删除，可改为停用", n)
	}
	return s.repos.Booking.DeleteShift(id)
}

// BulkCreate 批量生成排班，返回新增数量
func (s *BookingService) BulkCreate(req dto.BookingBulkReq) (int, error) {
	if len(req.StoreIDs) == 0 {
		return 0, apperr.BadRequest("请至少选择一个门店")
	}
	if len(req.Slots) == 0 {
		return 0, apperr.BadRequest("请至少添加一个时段")
	}
	from, err := parseBookingDate(req.DateFrom)
	if err != nil {
		return 0, apperr.BadRequest("开始日期格式应为 2026-11-10")
	}
	to, err := parseBookingDate(req.DateTo)
	if err != nil {
		return 0, apperr.BadRequest("结束日期格式应为 2026-11-10")
	}
	if to.Before(from) {
		return 0, apperr.BadRequest("结束日期不能早于开始日期")
	}
	if to.Sub(from) > 92*24*time.Hour {
		return 0, apperr.BadRequest("一次最多生成 3 个月的排班")
	}
	weekdays := map[int]bool{}
	for _, w := range req.Weekdays {
		if w >= 1 && w <= 7 {
			weekdays[w] = true
		}
	}
	slots := make([]dto.BookingSlot, 0, len(req.Slots))
	for _, sl := range req.Slots {
		sl.StartTime = strings.TrimSpace(sl.StartTime)
		sl.EndTime = strings.TrimSpace(sl.EndTime)
		st, err1 := parseBookingTime(sl.StartTime)
		et, err2 := parseBookingTime(sl.EndTime)
		if err1 != nil || err2 != nil {
			return 0, apperr.BadRequest("时段格式应为 09:00，请检查")
		}
		if !et.After(st) {
			return 0, apperr.BadRequest("时段「%s-%s」的结束时间必须晚于开始时间", sl.StartTime, sl.EndTime)
		}
		if sl.Capacity < 0 || sl.Capacity > 999 {
			return 0, apperr.BadRequest("时段「%s-%s」的可预约人数应在 0~999 之间", sl.StartTime, sl.EndTime)
		}
		slots = append(slots, sl)
	}
	remark := strings.TrimSpace(req.Remark)
	created := 0
	for _, sid := range req.StoreIDs {
		st, err := s.storeOf(sid)
		if err != nil {
			return created, err
		}
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			wd := int(d.Weekday())
			if wd == 0 { // 周日 = 7
				wd = 7
			}
			if len(weekdays) > 0 && !weekdays[wd] {
				continue
			}
			date := d.Format(bookingDateLayout)
			for _, sl := range slots {
				if _, err := s.repos.Booking.FindShiftBySlot(st.ID, date, sl.StartTime, sl.EndTime); err == nil {
					continue
				}
				if created >= 500 {
					return created, apperr.BadRequest("本次最多生成 500 个时段，请缩小日期范围后重试")
				}
				sh := &model.BookingShift{
					StoreID: st.ID, StoreCode: st.Code, StoreName: st.Name,
					ShiftDate: date, StartTime: sl.StartTime, EndTime: sl.EndTime,
					Capacity: sl.Capacity, Status: model.StatusEnabled, Remark: remark,
				}
				if err := s.repos.Booking.CreateShift(sh); err != nil {
					return created, apperr.Internal("批量生成中断，请检查数据后重试")
				}
				created++
			}
		}
	}
	return created, nil
}

// ---------- 后台：预约 ----------

// AdminOrders 预约记录
func (s *BookingService) AdminOrders(q dto.BookingOrderQuery) ([]model.BookingOrder, int64, error) {
	q.Normalize()
	f := repository.BookingOrderFilter{
		StoreID: q.StoreID, ShiftID: q.ShiftID, Status: strings.TrimSpace(q.Status),
		Source:   strings.TrimSpace(q.Source),
		DateFrom: strings.TrimSpace(q.DateFrom), DateTo: strings.TrimSpace(q.DateTo),
		Keyword: strings.TrimSpace(q.Keyword), Page: q.Page, PageSize: q.PageSize,
	}
	list, total, err := s.repos.Booking.Orders(f)
	if list == nil {
		list = []model.BookingOrder{}
	}
	return list, total, err
}

// ConfirmOrder 后台确认预约（待确认 → 已确认）
func (s *BookingService) ConfirmOrder(emp *model.Employee, id uint64) (*model.BookingOrder, error) {
	o, err := s.repos.Booking.FindOrder(id)
	if err != nil {
		return nil, apperr.NotFound("预约记录不存在")
	}
	switch o.Status {
	case model.BookingStatusBooked:
		o.Status = model.BookingStatusConfirmed
		o.OperatorName = emp.Name
	case model.BookingStatusConfirmed:
		return o, nil
	case model.BookingStatusCanceled:
		return nil, apperr.Conflict("该预约已取消，无法确认")
	default:
		return nil, apperr.Conflict("该预约当前状态为「%s」，无需确认", o.StatusText())
	}
	if err := s.repos.Booking.SaveOrder(o); err != nil {
		return nil, apperr.Internal("确认失败，请稍后再试")
	}
	return o, nil
}

// DoneOrder 后台标记到店完成
func (s *BookingService) DoneOrder(emp *model.Employee, id uint64) (*model.BookingOrder, error) {
	o, err := s.repos.Booking.FindOrder(id)
	if err != nil {
		return nil, apperr.NotFound("预约记录不存在")
	}
	switch o.Status {
	case model.BookingStatusBooked, model.BookingStatusConfirmed:
		o.Status = model.BookingStatusDone
		o.OperatorName = emp.Name
	case model.BookingStatusDone:
		return o, nil
	default:
		return nil, apperr.Conflict("该预约已取消，无法标记完成")
	}
	if err := s.repos.Booking.SaveOrder(o); err != nil {
		return nil, apperr.Internal("操作失败，请稍后再试")
	}
	return o, nil
}

// CancelOrder 后台取消预约
func (s *BookingService) CancelOrder(emp *model.Employee, id uint64, reason string) (*model.BookingOrder, error) {
	o, err := s.repos.Booking.FindOrder(id)
	if err != nil {
		return nil, apperr.NotFound("预约记录不存在")
	}
	if err := s.cancelOrder(o, emp.Name, reason); err != nil {
		return nil, err
	}
	return o, nil
}

// Stats 预约统计
func (s *BookingService) Stats() (repository.BookingStats, error) {
	t := today()
	weekEnd := time.Now().AddDate(0, 0, 7).Format(bookingDateLayout)
	return s.repos.Booking.Stats(t, weekEnd)
}
