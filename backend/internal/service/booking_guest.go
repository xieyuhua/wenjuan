package service

import (
	"regexp"
	"strings"
	"sync"
	"time"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/repository"
)

// 外部预约（免登录）：姓名 + 手机号即可下单，之后凭同一手机号查看 / 取消自己的预约。

var mobilePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)

// GuestShiftDays 外部预约页展示的可预约天数（含今天）
const GuestShiftDays = 14

// guestLimiter 简易滑动窗口限流：同一手机号 / 同一 IP 在窗口内最多提交若干次，防刷单
type guestLimiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
}

func newGuestLimiter() *guestLimiter { return &guestLimiter{hits: map[string][]time.Time{}} }

func (l *guestLimiter) allow(key string, limit int, window time.Duration) bool {
	if key == "" || limit <= 0 {
		return true
	}
	now := time.Now()
	cut := now.Add(-window)
	l.mu.Lock()
	defer l.mu.Unlock()
	keep := make([]time.Time, 0, len(l.hits[key])+1)
	for _, t := range l.hits[key] {
		if t.After(cut) {
			keep = append(keep, t)
		}
	}
	if len(keep) >= limit {
		l.hits[key] = keep
		return false
	}
	l.hits[key] = append(keep, now)
	return true
}

var guestBookingLimiter = newGuestLimiter()

// GuestOrderView 外部预约列表项（免登录页渲染用）
type GuestOrderView struct {
	model.BookingOrder
	StatusLabel string `json:"statusLabel"`
	CanCancel   bool   `json:"canCancel"`
}

// GuestEnabled 是否开放外部预约
func (s *BookingService) GuestEnabled() bool { return s.setting.BookingGuestEnabled() }

// GuestStores 外部预约可选门店（与员工端一致的启用门店）
func (s *BookingService) GuestStores() ([]dto.BookingStoreView, error) { return s.Stores() }

// GuestDates 从今天起的可预约日期（YYYY-MM-DD）
func GuestDates() []string {
	today := time.Now()
	out := make([]string, 0, GuestShiftDays)
	for i := 0; i < GuestShiftDays; i++ {
		out = append(out, today.AddDate(0, 0, i).Format(bookingDateLayout))
	}
	return out
}

// GuestBook 外部（免登录）预约
func (s *BookingService) GuestBook(req dto.GuestBookingReq, ip string) (*model.BookingOrder, error) {
	if !s.GuestEnabled() {
		return nil, apperr.BadRequest("当前未开放外部预约，请联系门店工作人员")
	}
	name := strings.TrimSpace(req.Name)
	mobile := strings.TrimSpace(req.Mobile)
	if n := len([]rune(name)); n < 2 || n > 20 {
		return nil, apperr.BadRequest("请填写 2-20 个字的姓名")
	}
	if !mobilePattern.MatchString(mobile) {
		return nil, apperr.BadRequest("请填写正确的 11 位手机号")
	}
	if !guestBookingLimiter.allow("mobile:"+mobile, 5, time.Minute) ||
		!guestBookingLimiter.allow("ip:"+ip, 20, time.Minute) {
		return nil, apperr.BadRequest("提交过于频繁，请稍后再试")
	}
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
	if _, err := s.repos.Booking.ActiveGuestOrder(sh.ID, mobile); err == nil {
		return nil, apperr.Conflict("该手机号已预约该时段，请勿重复提交")
	}
	ok, err := s.repos.Booking.ReserveShift(sh.ID)
	if err != nil {
		return nil, apperr.Internal("预约失败，请稍后再试")
	}
	if !ok {
		return nil, apperr.Conflict("该时段名额已满，请选择其他时段")
	}
	order := &model.BookingOrder{
		Source:  model.BookingSourceGuest,
		ShiftID: sh.ID, StoreID: sh.StoreID, StoreCode: sh.StoreCode, StoreName: sh.StoreName,
		ShiftDate: sh.ShiftDate, StartTime: sh.StartTime, EndTime: sh.EndTime,
		EmployeeID: 0, EmployeeName: name, EmployeeNo: "", Mobile: mobile,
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

// GuestOrders 凭手机号查看自己的外部预约
func (s *BookingService) GuestOrders(mobile string) ([]GuestOrderView, error) {
	if !s.GuestEnabled() {
		return nil, apperr.Forbidden("外部预约已关闭")
	}
	mobile = strings.TrimSpace(mobile)
	if !mobilePattern.MatchString(mobile) {
		return nil, apperr.BadRequest("请填写正确的 11 位手机号")
	}
	if !guestBookingLimiter.allow("query:"+mobile, 30, time.Minute) {
		return nil, apperr.BadRequest("查询过于频繁，请稍后再试")
	}
	f := repository.BookingOrderFilter{
		Mobile: mobile, Source: model.BookingSourceGuest, Page: 1, PageSize: 50,
	}
	list, _, err := s.repos.Booking.Orders(f)
	if err != nil {
		return nil, err
	}
	out := make([]GuestOrderView, 0, len(list))
	for _, o := range list {
		out = append(out, GuestOrderView{
			BookingOrder: o,
			StatusLabel:  o.StatusText(),
			CanCancel:    !o.IsCanceled() && o.Status != model.BookingStatusDone,
		})
	}
	return out, nil
}

// GuestCancel 外部预约：凭手机号取消自己的预约
func (s *BookingService) GuestCancel(mobile string, id uint64, reason string) (*model.BookingOrder, error) {
	if !s.GuestEnabled() {
		return nil, apperr.Forbidden("外部预约已关闭")
	}
	mobile = strings.TrimSpace(mobile)
	if !mobilePattern.MatchString(mobile) {
		return nil, apperr.BadRequest("请填写正确的 11 位手机号")
	}
	// 取消属于写操作，单独限流，防止对已知手机号持续尝试
	if !guestBookingLimiter.allow("cancel:"+mobile, 10, time.Minute) {
		return nil, apperr.BadRequest("操作过于频繁，请稍后再试")
	}
	o, err := s.repos.Booking.FindOrder(id)
	if err != nil {
		return nil, apperr.NotFound("预约记录不存在")
	}
	if !o.IsGuest() || !strings.EqualFold(strings.TrimSpace(o.Mobile), mobile) {
		return nil, apperr.Forbidden("只能取消本人手机号下的预约")
	}
	if err := s.cancelOrder(o, "外部预约-"+maskMobile(o.Mobile), reason); err != nil {
		return nil, err
	}
	return o, nil
}

// maskMobile 手机号脱敏：138****0001
func maskMobile(m string) string {
	m = strings.TrimSpace(m)
	if len(m) < 7 {
		return m
	}
	return m[:3] + "****" + m[len(m)-4:]
}
