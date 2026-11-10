package router

import "github.com/gin-gonic/gin"

// registerAdminBooking 门店预约（插件 booking）：排班与预约管理
func registerAdminBooking(admin *gin.RouterGroup, app *App) {
	h := app.Handlers

	admin.GET("/booking/shifts", h.Booking.AdminShifts)
	admin.POST("/booking/shifts", h.Booking.CreateShift)
	admin.POST("/booking/shifts/bulk", h.Booking.BulkCreate)
	admin.PUT("/booking/shifts/:id", h.Booking.UpdateShift)
	admin.DELETE("/booking/shifts/:id", h.Booking.DeleteShift)

	// 排班表格：模板下载 / 导入 / 导出
	admin.GET("/booking/shifts/template", h.Booking.ShiftTemplate)
	admin.POST("/booking/shifts/import", h.Booking.ImportShifts)
	admin.GET("/booking/shifts/export", h.Booking.ExportShifts)

	admin.GET("/booking/orders", h.Booking.AdminOrders)
	admin.POST("/booking/orders/:id/confirm", h.Booking.Confirm)
	admin.POST("/booking/orders/:id/done", h.Booking.Done)
	admin.POST("/booking/orders/:id/cancel", h.Booking.Cancel)
	admin.GET("/booking/stats", h.Booking.Stats)
}
