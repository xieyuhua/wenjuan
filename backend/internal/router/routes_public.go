package router

import "github.com/gin-gonic/gin"

// registerPublic 免登录接口：公开配置、账号密码登录、企业微信授权
func registerPublic(api *gin.RouterGroup, app *App) {
	h := app.Handlers
	api.GET("/public/config", h.Auth.PublicConfig)
	api.POST("/auth/login", h.Auth.Login)
	api.GET("/auth/wecom/url", h.Auth.WeComURL)
	api.GET("/auth/wecom/callback", h.Auth.WeComCallback)
	api.POST("/auth/wecom/mock-login", h.Auth.MockLogin)
}
