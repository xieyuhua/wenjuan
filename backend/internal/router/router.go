package router

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"formcenter/internal/bootstrap"
	"formcenter/internal/middleware"
	"formcenter/internal/pkg/response"
	"formcenter/internal/version"
)

// App 路由注册需要的应用上下文（配置 / 依赖 / handler），别名便于各 routes_*.go 使用
type App = bootstrap.App

// New 注册全部路由。路由按业务域拆到 routes_*.go，静态托管在 static.go。
func New(app *bootstrap.App) *gin.Engine {
	cfg := app.Config
	if cfg.IsProd() {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.MaxMultipartMemory = 16 << 20
	r.Use(gin.Logger(), gin.Recovery(), middleware.CORS())

	base := strings.TrimRight(cfg.App.BasePath, "/")

	// 静态资源缓存策略：带 hash 的 assets 长缓存；入口 HTML 不缓存。
	// 否则发版后仍开着旧页面的客户端会拿着旧 index.html 去加载已被删除的 chunk，表现为「页面内容区空白」
	r.Use(func(c *gin.Context) {
		p := c.Request.URL.Path
		switch {
		case strings.HasPrefix(p, "/assets/"):
			c.Header("Cache-Control", "public, max-age=31536000, immutable")
		case !strings.HasPrefix(p, base) && !strings.HasPrefix(p, "/uploads"):
			c.Header("Cache-Control", "no-cache, no-store, must-revalidate")
			c.Header("Pragma", "no-cache")
		}
		c.Next()
	})

	// 静态资源：上传的图片
	r.Static("/uploads", cfg.App.UploadDir)

	api := r.Group(base)
	api.GET("/healthz", healthHandler(app))
	r.GET("/healthz", healthHandler(app))

	registerPublic(api, app)
	registerAuth(api, app)
	registerAdmin(api, app)

	mountWeb(r, base)

	return r
}

// healthHandler 健康检查：同时暴露服务状态、数据库类型、前端产物是否存在、回跳地址
func healthHandler(app *bootstrap.App) gin.HandlerFunc {
	cfg := app.Config
	return func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok", "env": cfg.App.Env, "db": cfg.Database.Driver,
			"version": version.Version,
			"web":     dirExists("./web"), "webUrl": cfg.App.WebURL,
			"time": time.Now().Format(time.DateTime)})
	}
}
