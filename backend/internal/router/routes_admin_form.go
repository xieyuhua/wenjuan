package router

import "github.com/gin-gonic/gin"

// registerAdminForm 表单中心模块（插件 form）：概览统计、表单定义、提交记录、核销与导出
func registerAdminForm(admin *gin.RouterGroup, app *App) {
	h := app.Handlers

	admin.GET("/stats", h.Submission.Stats)

	// 表单定义 + 字段类型
	admin.GET("/form-field-types", h.Form.FieldTypes)
	admin.GET("/forms", h.Form.AdminList)
	admin.POST("/forms", h.Form.Create)
	admin.GET("/forms/:id", h.Form.AdminDetail)
	admin.PUT("/forms/:id", h.Form.Update)
	admin.PUT("/forms/:id/status", h.Form.SetStatus)
	admin.DELETE("/forms/:id", h.Form.Delete)

	// 提交记录 + 核销 + 导出
	admin.GET("/submissions", h.Submission.AdminList)
	admin.GET("/submissions/:id", h.Submission.Detail)
	admin.POST("/submissions/:id/verify", h.Submission.Verify)
	admin.POST("/submissions/:id/reject", h.Submission.Reject)
	admin.POST("/submissions/:id/cancel", h.Submission.CancelAdmin)
	admin.DELETE("/submissions/:id", h.Submission.Delete)
	admin.GET("/export/submissions", h.Submission.Export)
}
