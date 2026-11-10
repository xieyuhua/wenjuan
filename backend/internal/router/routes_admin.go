package router

import (
	"github.com/gin-gonic/gin"

	"formcenter/internal/middleware"
)

// registerAdmin 后台管理：统一挂鉴权、管理员校验、插件模块门禁与操作日志
func registerAdmin(api *gin.RouterGroup, app *App) {
	admin := api.Group("/admin")
	admin.Use(middleware.Auth(app.JWT, app.Repos), middleware.RequireAdmin(), app.Handlers.Plugin.Gate(), middleware.Audit(app.Repos))

	registerAdminPlugin(admin, app)
	registerAdminForm(admin, app)
	registerAdminStore(admin, app)
	registerAdminOrg(admin, app)
	registerAdminSetting(admin, app)
	registerAdminWorkbench(admin, app)
	registerAdminBooking(admin, app)
}
