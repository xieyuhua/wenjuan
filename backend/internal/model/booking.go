package model

import "time"

// 插件模块标识：门店预约与排班
const PluginKeyBooking = "booking"

// 预约状态
const (
	BookingStatusBooked    = "booked"    // 已预约
	BookingStatusConfirmed = "confirmed" // 已确认
	BookingStatusDone      = "done"      // 已完成（已到店）
	BookingStatusCanceled  = "canceled"  // 已取消
)

// 预约来源
const (
	BookingSourceEmployee = "employee" // 员工预约：登录后从工作台入口下单
	BookingSourceGuest    = "guest"    // 外部预约：免登录，填姓名 + 手机号下单
)

// BookingShift 门店排班（一个可预约时段）
type BookingShift struct {
	ID        uint64    `gorm:"primaryKey" json:"id"`
	StoreID   uint64    `gorm:"index" json:"storeId"`
	StoreCode string    `gorm:"size:32;index" json:"storeCode"`
	StoreName string    `gorm:"size:64" json:"storeName"`
	ShiftDate string    `gorm:"size:10;index" json:"shiftDate"` // 2026-11-10
	StartTime string    `gorm:"size:5" json:"startTime"`        // 09:00
	EndTime   string    `gorm:"size:5" json:"endTime"`          // 10:00
	Capacity  int       `gorm:"default:0" json:"capacity"`      // 0 = 不限人数
	Booked    int       `gorm:"default:0" json:"booked"`        // 已占用名额
	Status    int8      `gorm:"not null;default:1;index" json:"status"`
	Remark    string    `gorm:"size:255" json:"remark"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// IsEnabled 排班是否可预约
func (s *BookingShift) IsEnabled() bool { return s.Status == StatusEnabled }

// Remain 剩余名额，-1 表示不限
func (s *BookingShift) Remain() int {
	if s.Capacity <= 0 {
		return -1
	}
	r := s.Capacity - s.Booked
	if r < 0 {
		return 0
	}
	return r
}

// Slot 时段展示文本
func (s *BookingShift) Slot() string { return s.StartTime + "-" + s.EndTime }

// BookingOrder 预约记录
type BookingOrder struct {
	ID           uint64     `gorm:"primaryKey" json:"id"`
	Code         string     `gorm:"size:32;uniqueIndex" json:"code"`
	Source       string     `gorm:"size:16;index;default:'employee'" json:"source"` // employee / guest
	ShiftID      uint64     `gorm:"index" json:"shiftId"`
	StoreID      uint64     `gorm:"index" json:"storeId"`
	StoreCode    string     `gorm:"size:32" json:"storeCode"`
	StoreName    string     `gorm:"size:64" json:"storeName"`
	ShiftDate    string     `gorm:"size:10;index" json:"shiftDate"`
	StartTime    string     `gorm:"size:5" json:"startTime"`
	EndTime      string     `gorm:"size:5" json:"endTime"`
	EmployeeID   uint64     `gorm:"index" json:"employeeId"`
	EmployeeName string     `gorm:"size:64" json:"employeeName"`
	EmployeeNo   string     `gorm:"size:32" json:"employeeNo"`
	Mobile       string     `gorm:"size:32" json:"mobile"`
	Status       string     `gorm:"size:16;index" json:"status"`
	Remark       string     `gorm:"size:255" json:"remark"`
	OperatorName string     `gorm:"size:64" json:"operatorName"` // 后台确认 / 取消操作人
	CancelAt     *time.Time `json:"cancelAt"`
	CancelReason string     `gorm:"size:255" json:"cancelReason"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

// IsCanceled 是否已取消
func (o *BookingOrder) IsCanceled() bool { return o.Status == BookingStatusCanceled }

// StatusText 状态中文
func (o *BookingOrder) StatusText() string {
	switch o.Status {
	case BookingStatusBooked:
		return "已预约"
	case BookingStatusConfirmed:
		return "已确认"
	case BookingStatusDone:
		return "已完成"
	case BookingStatusCanceled:
		return "已取消"
	default:
		return o.Status
	}
}

// Slot 时段展示文本
func (o *BookingOrder) Slot() string { return o.StartTime + "-" + o.EndTime }

// IsGuest 是否外部（免登录）预约
func (o *BookingOrder) IsGuest() bool { return o.Source == BookingSourceGuest }

// SourceText 来源中文
func (o *BookingOrder) SourceText() string {
	if o.IsGuest() {
		return "外部预约"
	}
	return "员工预约"
}
