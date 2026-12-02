package router

import (
	"github.com/gin-gonic/gin"

	"formcenter/internal/middleware"
)

// registerAuth 登录后接口（企业微信 H5 + 外部网页共用）
func registerAuth(api *gin.RouterGroup, app *App) {
	h := app.Handlers

	auth := api.Group("")
	auth.Use(middleware.Auth(app.JWT, app.Repos), h.Plugin.Gate())

	registerAuthAccount(auth, app)
	registerAuthForm(auth, app)
	registerAuthStore(auth, app)
	registerAuthSubmission(auth, app)
	registerAuthWorkbench(auth, app)
	registerAuthBooking(auth, app)
	registerAuthUpload(auth, app)
}

// registerAuthAccount 账号自身
func registerAuthAccount(auth *gin.RouterGroup, app *App) {
	h := app.Handlers
	auth.GET("/auth/me", h.Auth.Me)
	auth.POST("/auth/logout", h.Auth.Logout)
	auth.PUT("/auth/password", h.Auth.ChangePassword)

	// 当前登录人可用的插件模块（表单中心 / 门店预约 / 后续新插件）
	auth.GET("/plugins", h.Plugin.Modules)
}

// registerAuthForm 表单：我的待办列表 / 详情
func registerAuthForm(auth *gin.RouterGroup, app *App) {
	h := app.Handlers
	auth.GET("/forms", h.Form.Cards)
	auth.GET("/forms/:id", h.Form.Detail)
}

// registerAuthStore 门店下拉搜索
func registerAuthStore(auth *gin.RouterGroup, app *App) {
	h := app.Handlers
	auth.GET("/stores/search", h.Store.Search)
}

// registerAuthSubmission 提交记录：我的 + 本人核销 + 核销台查询
func registerAuthSubmission(auth *gin.RouterGroup, app *App) {
	h := app.Handlers
	auth.POST("/submissions", h.Submission.Create)
	auth.GET("/my/submissions", h.Submission.Mine)
	auth.GET("/my/submissions/summary", h.Submission.MineSummary)
	auth.GET("/my/export", h.Submission.MineExport)
	// 表单提交记录（按表单配置的导出权限：全部成员 / 仅指定工号 / 关闭）
	auth.GET("/my/exportable-forms", h.Submission.ExportableForms)
	auth.GET("/my/form-records", h.Submission.FormRecords)
	auth.GET("/my/form-export", h.Submission.ExportFormRecords)
	auth.GET("/submissions/:id", h.Submission.Detail)
	auth.POST("/submissions/:id/cancel", h.Submission.Cancel)

	// 核销：本人/同部门同事（是否允许由「核销权限」开关决定）+ 核销台查询
	auth.POST("/submissions/:id/verify", h.Submission.VerifySelf)
	auth.GET("/verify/forms", h.Submission.VerifyForms)
	auth.GET("/verify/records", h.Submission.VerifyDesk)
}

// registerAuthWorkbench 工作台（首页）：分类 + 入口
func registerAuthWorkbench(auth *gin.RouterGroup, app *App) {
	h := app.Handlers
	auth.GET("/workbench", h.Workbench.Boards)
	auth.POST("/workbench/apps/:id/open", h.Workbench.Open)
}

// registerAuthBooking 门店预约（插件 booking）：员工端
func registerAuthBooking(auth *gin.RouterGroup, app *App) {
	h := app.Handlers
	auth.GET("/booking/config", h.Booking.Config)
	auth.GET("/booking/stores", h.Booking.Stores)
	auth.GET("/booking/shifts", h.Booking.Shifts)
	auth.GET("/booking/orders/mine", h.Booking.MyOrders)
	auth.GET("/booking/orders/scope", h.Booking.ScopeOrders)
	auth.POST("/booking/orders", h.Booking.Create)
	auth.POST("/booking/orders/:id/checkin", h.Booking.Checkin)
	auth.POST("/booking/orders/:id/cancel", h.Booking.CancelMine)
}

// registerAuthUpload 图片上传（表单图标/图片字段）
func registerAuthUpload(auth *gin.RouterGroup, app *App) {
	h := app.Handlers
	auth.POST("/upload", h.Upload.Upload)
}
