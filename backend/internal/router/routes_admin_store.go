package router

import "github.com/gin-gonic/gin"

// registerAdminStore 门店维护 + 门店/组织/人员的 Excel 导入导出核查
func registerAdminStore(admin *gin.RouterGroup, app *App) {
	h := app.Handlers

	admin.GET("/stores", h.Store.List)
	admin.GET("/stores/regions", h.Store.Regions)
	admin.GET("/stores/:id", h.Store.Detail)
	admin.GET("/stores/:id/members", h.Store.Members)
	admin.POST("/stores", h.Store.Create)
	admin.PUT("/stores/:id", h.Store.Update)
	admin.DELETE("/stores/:id", h.Store.Delete)

	admin.GET("/import/template", h.Import.Template)
	admin.POST("/import/org", h.Import.Upload)
	admin.GET("/import/export", h.Import.Export)
	admin.GET("/import/check", h.Import.Check)
}
