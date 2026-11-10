package router

import "github.com/gin-gonic/gin"

// registerAdminPlugin 插件模块管理（分模块呈现，配置可见范围：组织架构 / 部门 / 工号）
func registerAdminPlugin(admin *gin.RouterGroup, app *App) {
	h := app.Handlers
	admin.GET("/plugins", h.Plugin.AdminList)
	admin.PUT("/plugins/:id", h.Plugin.Update)
}
