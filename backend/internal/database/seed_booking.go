package database

import (
	"fmt"
	"log"
	"time"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

// seedBooking 门店预约演示数据：给 3 家门店生成未来 7 天、每天 3 个时段，并放 1 条演示预约。
func seedBooking(db *gorm.DB) error {
	if countOf(db, &model.BookingShift{}) > 0 {
		return nil
	}
	codes := []string{"SH001", "SH002", "GZ001"}
	slots := []struct {
		Start, End string
		Capacity   int
	}{
		{"09:00", "10:00", 6},
		{"10:30", "11:30", 6},
		{"14:00", "15:00", 4},
	}
	now := time.Now()
	shifts := make([]model.BookingShift, 0, len(codes)*7*len(slots))
	for _, code := range codes {
		var st model.Store
		if err := db.Where("code = ?", code).First(&st).Error; err != nil {
			continue
		}
		for d := 0; d < 7; d++ {
			date := now.AddDate(0, 0, d).Format("2006-01-02")
			for _, sl := range slots {
				shifts = append(shifts, model.BookingShift{
					StoreID: st.ID, StoreCode: st.Code, StoreName: st.Name,
					ShiftDate: date, StartTime: sl.Start, EndTime: sl.End,
					Capacity: sl.Capacity, Status: model.StatusEnabled,
					Remark: "演示排班",
				})
			}
		}
	}
	if len(shifts) == 0 {
		return nil
	}
	if err := db.Create(&shifts).Error; err != nil {
		return fmt.Errorf("初始化门店排班失败: %w", err)
	}

	// 演示预约：张三预约明天上海南京东路店 09:00-10:00
	var emp model.Employee
	if err := db.Where("employee_no = ?", "E1001").First(&emp).Error; err == nil {
		var sh model.BookingShift
		tomorrow := now.AddDate(0, 0, 1).Format("2006-01-02")
		if err := db.Where("store_code = ? AND shift_date = ? AND start_time = ?", "SH001", tomorrow, "09:00").
			First(&sh).Error; err == nil {
			code := fmt.Sprintf("YY%s30001", now.Format("060102"))
			order := model.BookingOrder{
				Code: code, Source: model.BookingSourceEmployee,
				ShiftID: sh.ID, StoreID: sh.StoreID, StoreCode: sh.StoreCode, StoreName: sh.StoreName,
				ShiftDate: sh.ShiftDate, StartTime: sh.StartTime, EndTime: sh.EndTime,
				EmployeeID: emp.ID, EmployeeName: emp.Name, EmployeeNo: emp.EmployeeNo, Mobile: emp.Mobile,
				Status: model.BookingStatusBooked, Remark: "演示预约：到店办理业务",
			}
			if err := db.Create(&order).Error; err == nil {
				_ = db.Model(&model.BookingShift{}).Where("id = ?", sh.ID).
					UpdateColumn("booked", gorm.Expr("booked + 1")).Error
			}
		}
	}

	// 演示预约：外部客户（免登录，手机号 13900000009）预约明天上海南京东路店 10:30-11:30
	var guestShift model.BookingShift
	if err := db.Where("store_code = ? AND shift_date = ? AND start_time = ?", "SH001",
		now.AddDate(0, 0, 1).Format("2006-01-02"), "10:30").First(&guestShift).Error; err == nil {
		guestOrder := model.BookingOrder{
			Code: fmt.Sprintf("YY%s30002", now.Format("060102")), Source: model.BookingSourceGuest,
			ShiftID: guestShift.ID, StoreID: guestShift.StoreID, StoreCode: guestShift.StoreCode, StoreName: guestShift.StoreName,
			ShiftDate: guestShift.ShiftDate, StartTime: guestShift.StartTime, EndTime: guestShift.EndTime,
			EmployeeID: 0, EmployeeName: "王女士", EmployeeNo: "", Mobile: "13900000009",
			Status: model.BookingStatusBooked, Remark: "演示预约：外部客户到店咨询",
		}
		if err := db.Create(&guestOrder).Error; err == nil {
			_ = db.Model(&model.BookingShift{}).Where("id = ?", guestShift.ID).
				UpdateColumn("booked", gorm.Expr("booked + 1")).Error
		}
	}
	log.Printf("[seed] 已写入门店排班：%d 个时段", len(shifts))
	return nil
}
