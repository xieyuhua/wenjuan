package repository

import (
	"strings"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

// BookingRepo 排班与预约数据访问
type BookingRepo struct{ db *gorm.DB }

// BookingShiftFilter 排班查询条件
type BookingShiftFilter struct {
	StoreID  uint64
	Date     string
	DateFrom string
	DateTo   string
	Status   *int8
	Page     int
	PageSize int
}

// BookingOrderFilter 预约查询条件
type BookingOrderFilter struct {
	StoreID    uint64
	ShiftID    uint64
	EmployeeID uint64
	Source     string
	Mobile     string
	Status     string
	DateFrom   string
	DateTo     string
	Keyword    string
	Page       int
	PageSize   int
}

func (r *BookingRepo) DB() *gorm.DB { return r.db }

// Shifts 排班列表（后台）
func (r *BookingRepo) Shifts(f BookingShiftFilter) ([]model.BookingShift, int64, error) {
	q := r.db.Model(&model.BookingShift{})
	if f.StoreID > 0 {
		q = q.Where("store_id = ?", f.StoreID)
	}
	if f.Date != "" {
		q = q.Where("shift_date = ?", f.Date)
	}
	if f.DateFrom != "" {
		q = q.Where("shift_date >= ?", f.DateFrom)
	}
	if f.DateTo != "" {
		q = q.Where("shift_date <= ?", f.DateTo)
	}
	if f.Status != nil {
		q = q.Where("status = ?", *f.Status)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.BookingShift
	err := q.Order("shift_date ASC, start_time ASC, id ASC").
		Offset((f.Page - 1) * f.PageSize).Limit(f.PageSize).Find(&list).Error
	return list, total, err
}

// ShiftsOnDate 某门店某天的排班（员工端）
func (r *BookingRepo) ShiftsOnDate(storeID uint64, date string) ([]model.BookingShift, error) {
	var list []model.BookingShift
	q := r.db.Where("status = ?", model.StatusEnabled).Where("shift_date = ?", date)
	if storeID > 0 {
		q = q.Where("store_id = ?", storeID)
	}
	err := q.Order("start_time ASC, id ASC").Find(&list).Error
	return list, err
}

func (r *BookingRepo) FindShift(id uint64) (*model.BookingShift, error) {
	var s model.BookingShift
	if err := r.db.First(&s, id).Error; err != nil {
		return nil, err
	}
	return &s, nil
}

// FindShiftBySlot 查同门店同日同时段是否已存在
func (r *BookingRepo) FindShiftBySlot(storeID uint64, date, start, end string) (*model.BookingShift, error) {
	var s model.BookingShift
	err := r.db.Where("store_id = ? AND shift_date = ? AND start_time = ? AND end_time = ?", storeID, date, start, end).
		First(&s).Error
	if err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *BookingRepo) CreateShift(s *model.BookingShift) error { return r.db.Create(s).Error }

func (r *BookingRepo) SaveShift(s *model.BookingShift) error { return r.db.Save(s).Error }

func (r *BookingRepo) DeleteShift(id uint64) error {
	return r.db.Delete(&model.BookingShift{}, id).Error
}

// ReserveShift 原子占用一个名额；返回 false 表示已满或已停用
func (r *BookingRepo) ReserveShift(id uint64) (bool, error) {
	res := r.db.Model(&model.BookingShift{}).
		Where("id = ? AND status = ? AND (capacity = 0 OR booked < capacity)", id, model.StatusEnabled).
		UpdateColumn("booked", gorm.Expr("booked + 1"))
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

// ReleaseShift 释放一个名额（不会低于 0）
func (r *BookingRepo) ReleaseShift(id uint64) error {
	return r.db.Model(&model.BookingShift{}).Where("id = ? AND booked > 0", id).
		UpdateColumn("booked", gorm.Expr("booked - 1")).Error
}

// Orders 预约列表
func (r *BookingRepo) Orders(f BookingOrderFilter) ([]model.BookingOrder, int64, error) {
	q := r.db.Model(&model.BookingOrder{})
	if f.StoreID > 0 {
		q = q.Where("store_id = ?", f.StoreID)
	}
	if f.ShiftID > 0 {
		q = q.Where("shift_id = ?", f.ShiftID)
	}
	if f.EmployeeID > 0 {
		q = q.Where("employee_id = ?", f.EmployeeID)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Source != "" {
		q = q.Where("source = ?", f.Source)
	}
	if f.Mobile != "" {
		q = q.Where("mobile = ?", f.Mobile)
	}
	if f.DateFrom != "" {
		q = q.Where("shift_date >= ?", f.DateFrom)
	}
	if f.DateTo != "" {
		q = q.Where("shift_date <= ?", f.DateTo)
	}
	if kw := strings.TrimSpace(f.Keyword); kw != "" {
		like := "%" + kw + "%"
		q = q.Where("code LIKE ? OR employee_name LIKE ? OR employee_no LIKE ? OR mobile LIKE ? OR store_name LIKE ?", like, like, like, like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var list []model.BookingOrder
	err := q.Order("shift_date DESC, start_time DESC, id DESC").
		Offset((f.Page - 1) * f.PageSize).Limit(f.PageSize).Find(&list).Error
	return list, total, err
}

func (r *BookingRepo) FindOrder(id uint64) (*model.BookingOrder, error) {
	var o model.BookingOrder
	if err := r.db.First(&o, id).Error; err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *BookingRepo) CreateOrder(o *model.BookingOrder) error { return r.db.Create(o).Error }

func (r *BookingRepo) SaveOrder(o *model.BookingOrder) error { return r.db.Save(o).Error }

// ActiveOrder 同一时段同一人的有效预约（未取消、未完成）
func (r *BookingRepo) ActiveOrder(shiftID, employeeID uint64) (*model.BookingOrder, error) {
	var o model.BookingOrder
	err := r.db.Where("shift_id = ? AND employee_id = ? AND status IN ?", shiftID, employeeID,
		[]string{model.BookingStatusBooked, model.BookingStatusConfirmed}).First(&o).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// ActiveGuestOrder 同一手机号在同一时段的有效预约（外部预约防重复）
func (r *BookingRepo) ActiveGuestOrder(shiftID uint64, mobile string) (*model.BookingOrder, error) {
	var o model.BookingOrder
	err := r.db.Where("shift_id = ? AND mobile = ? AND status IN ?", shiftID, mobile,
		[]string{model.BookingStatusBooked, model.BookingStatusConfirmed}).First(&o).Error
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// CountActiveOrders 时段下未取消的预约数
func (r *BookingRepo) CountActiveOrders(shiftID uint64) (int64, error) {
	var n int64
	err := r.db.Model(&model.BookingOrder{}).Where("shift_id = ? AND status <> ?", shiftID, model.BookingStatusCanceled).
		Count(&n).Error
	return n, err
}

// BookingStats 预约统计
type BookingStats struct {
	Today    int64 `json:"today"`
	Pending  int64 `json:"pending"`
	Week     int64 `json:"week"`
	Canceled int64 `json:"canceled"`
	Total    int64 `json:"total"`
}

// Stats 汇总统计
func (r *BookingRepo) Stats(today, weekEnd string) (BookingStats, error) {
	var st BookingStats
	db := r.db.Model(&model.BookingOrder{})
	if err := db.Where("shift_date = ?", today).Count(&st.Today).Error; err != nil {
		return st, err
	}
	if err := r.db.Model(&model.BookingOrder{}).Where("status = ?", model.BookingStatusBooked).Count(&st.Pending).Error; err != nil {
		return st, err
	}
	if err := r.db.Model(&model.BookingOrder{}).
		Where("shift_date >= ? AND shift_date <= ?", today, weekEnd).Count(&st.Week).Error; err != nil {
		return st, err
	}
	if err := r.db.Model(&model.BookingOrder{}).Where("status = ?", model.BookingStatusCanceled).Count(&st.Canceled).Error; err != nil {
		return st, err
	}
	if err := r.db.Model(&model.BookingOrder{}).Count(&st.Total).Error; err != nil {
		return st, err
	}
	return st, nil
}
