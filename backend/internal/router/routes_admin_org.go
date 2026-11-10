package router

import "github.com/gin-gonic/gin"

// registerAdminOrg 组织架构：部门树、成员、企业微信通讯录同步（异步任务）
func registerAdminOrg(admin *gin.RouterGroup, app *App) {
	h := app.Handlers

	admin.GET("/org/tree", h.Org.Tree)
	admin.GET("/org/depts/options", h.Org.DeptOptions)
	admin.POST("/org/depts", h.Org.CreateDept)
	admin.PUT("/org/depts/:id", h.Org.UpdateDept)
	admin.DELETE("/org/depts/:id", h.Org.DeleteDept)
	admin.GET("/org/employees", h.Org.Employees)
	admin.POST("/org/employees", h.Org.CreateEmployee)
	admin.PUT("/org/employees/:id", h.Org.UpdateEmployee)
	admin.DELETE("/org/employees/:id", h.Org.DeleteEmployee)
	admin.POST("/org/employees/:id/reset-password", h.Org.ResetPassword)
	admin.POST("/org/sync", h.Org.Sync)
	admin.GET("/org/sync/progress", h.Org.SyncProgress)
}
