package router

import "github.com/gin-gonic/gin"

// registerAdminWorkbench 工作台维护（分类 + 入口 + 拖动排序）
func registerAdminWorkbench(admin *gin.RouterGroup, app *App) {
	h := app.Handlers

	admin.GET("/workbench", h.Workbench.AdminList)
	admin.POST("/workbench/categories", h.Workbench.CreateCategory)
	admin.PUT("/workbench/categories/:id", h.Workbench.UpdateCategory)
	admin.DELETE("/workbench/categories/:id", h.Workbench.DeleteCategory)
	admin.PUT("/workbench/sort/categories", h.Workbench.SortCategories)
	admin.POST("/workbench/apps", h.Workbench.CreateApp)
	admin.PUT("/workbench/apps/:id", h.Workbench.UpdateApp)
	admin.DELETE("/workbench/apps/:id", h.Workbench.DeleteApp)
	admin.PUT("/workbench/sort/apps", h.Workbench.SortApps)
}
