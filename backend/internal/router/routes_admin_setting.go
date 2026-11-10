package router

import "github.com/gin-gonic/gin"

// registerAdminSetting 系统设置 / 装修（平台级） / 操作日志
func registerAdminSetting(admin *gin.RouterGroup, app *App) {
	h := app.Handlers

	admin.GET("/settings", h.Setting.All)
	admin.PUT("/settings", h.Setting.Update)
	admin.PUT("/settings/switch", h.Setting.UpdateSwitch)
	admin.PUT("/settings/appearance", h.Setting.UpdateAppearance)
	admin.GET("/logs", h.Log.List)
}
