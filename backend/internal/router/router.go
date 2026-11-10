package router

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"formcenter/internal/bootstrap"
	"formcenter/internal/middleware"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/response"
)

// New 注册全部路由。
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

	h := app.Handlers

	health := func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok", "env": cfg.App.Env, "db": cfg.Database.Driver,
			"web": dirExists("./web"), "webUrl": cfg.App.WebURL,
			"time": time.Now().Format(time.DateTime)})
	}
	r.GET("/healthz", health)

	api := r.Group(base)
	api.GET("/healthz", health)

	// ---------- 免登录 ----------
	api.GET("/public/config", h.Auth.PublicConfig)
	api.POST("/auth/login", h.Auth.Login)
	api.GET("/auth/wecom/url", h.Auth.WeComURL)
	api.GET("/auth/wecom/callback", h.Auth.WeComCallback)
	api.POST("/auth/wecom/mock-login", h.Auth.MockLogin)

	// ---------- 登录后（企业微信 H5 + 外部网页共用） ----------
	auth := api.Group("")
	auth.Use(middleware.Auth(app.JWT, app.Repos), h.Plugin.Gate())
	{
		auth.GET("/auth/me", h.Auth.Me)
		auth.POST("/auth/logout", h.Auth.Logout)
		auth.PUT("/auth/password", h.Auth.ChangePassword)

		// 当前登录人可用的插件模块（表单中心 / 后续新插件）
		auth.GET("/plugins", h.Plugin.Modules)

		// 表单：我的待办列表 / 详情
		auth.GET("/forms", h.Form.Cards)
		auth.GET("/forms/:id", h.Form.Detail)

		// 门店下拉搜索
		auth.GET("/stores/search", h.Store.Search)

		// 提交记录：我的
		auth.POST("/submissions", h.Submission.Create)
		auth.GET("/my/submissions", h.Submission.Mine)
		auth.GET("/my/submissions/summary", h.Submission.MineSummary)
		auth.GET("/my/export", h.Submission.MineExport)
		auth.GET("/submissions/:id", h.Submission.Detail)
		auth.POST("/submissions/:id/cancel", h.Submission.Cancel)

		// 核销：本人/同部门同事（是否允许由「核销权限」开关决定）+ 核销台查询
		auth.POST("/submissions/:id/verify", h.Submission.VerifySelf)
		auth.GET("/verify/forms", h.Submission.VerifyForms)
		auth.GET("/verify/records", h.Submission.VerifyDesk)

		// 工作台（首页）：分类 + 入口；打开入口时在地址后追加授权参数
		auth.GET("/workbench", h.Workbench.Boards)
		auth.POST("/workbench/apps/:id/open", h.Workbench.Open)

		// 门店预约（插件 booking）：员工端
		auth.GET("/booking/config", h.Booking.Config)
		auth.GET("/booking/stores", h.Booking.Stores)
		auth.GET("/booking/shifts", h.Booking.Shifts)
		auth.GET("/booking/orders/mine", h.Booking.MyOrders)
		auth.GET("/booking/orders/scope", h.Booking.ScopeOrders)
		auth.POST("/booking/orders", h.Booking.Create)
		auth.POST("/booking/orders/:id/checkin", h.Booking.Checkin)
		auth.POST("/booking/orders/:id/cancel", h.Booking.CancelMine)

		// 图片上传（表单图标/图片字段）
		auth.POST("/upload", h.Upload.Upload)
	}

	// ---------- 后台管理 ----------
	admin := api.Group("/admin")
	admin.Use(middleware.Auth(app.JWT, app.Repos), middleware.RequireAdmin(), h.Plugin.Gate(), middleware.Audit(app.Repos))
	{
		admin.GET("/stats", h.Submission.Stats)

		// 插件模块管理（分模块呈现，配置可见范围：组织架构 / 部门 / 工号）
		admin.GET("/plugins", h.Plugin.AdminList)
		admin.PUT("/plugins/:id", h.Plugin.Update)

		// 表单定义 + 装修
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

		// 门店维护
		admin.GET("/stores", h.Store.List)
		admin.GET("/stores/regions", h.Store.Regions)
		admin.GET("/stores/:id", h.Store.Detail)
		admin.GET("/stores/:id/members", h.Store.Members)
		admin.POST("/stores", h.Store.Create)
		admin.PUT("/stores/:id", h.Store.Update)
		admin.DELETE("/stores/:id", h.Store.Delete)

		// 组织架构 / 门店 / 门店人员：统一 Excel 导入、模板、导出核查
		admin.GET("/import/template", h.Import.Template)
		admin.POST("/import/org", h.Import.Upload)
		admin.GET("/import/export", h.Import.Export)
		admin.GET("/import/check", h.Import.Check)

		// 组织架构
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

		// 设置 / 装修 / 日志
		admin.GET("/settings", h.Setting.All)
		admin.PUT("/settings", h.Setting.Update)
		admin.PUT("/settings/switch", h.Setting.UpdateSwitch)
		admin.PUT("/settings/appearance", h.Setting.UpdateAppearance)
		admin.GET("/logs", h.Log.List)

		// 工作台维护（分类 + 入口 + 拖动排序）
		admin.GET("/workbench", h.Workbench.AdminList)
		admin.POST("/workbench/categories", h.Workbench.CreateCategory)
		admin.PUT("/workbench/categories/:id", h.Workbench.UpdateCategory)
		admin.DELETE("/workbench/categories/:id", h.Workbench.DeleteCategory)
		admin.PUT("/workbench/sort/categories", h.Workbench.SortCategories)
		admin.POST("/workbench/apps", h.Workbench.CreateApp)
		admin.PUT("/workbench/apps/:id", h.Workbench.UpdateApp)
		admin.DELETE("/workbench/apps/:id", h.Workbench.DeleteApp)
		admin.PUT("/workbench/sort/apps", h.Workbench.SortApps)

		// 门店预约（插件 booking）：排班与预约管理
		admin.GET("/booking/shifts", h.Booking.AdminShifts)
		admin.POST("/booking/shifts", h.Booking.CreateShift)
		admin.POST("/booking/shifts/bulk", h.Booking.BulkCreate)
		admin.PUT("/booking/shifts/:id", h.Booking.UpdateShift)
		admin.DELETE("/booking/shifts/:id", h.Booking.DeleteShift)
		// 排班表格：模板下载 / 导入 / 导出
		admin.GET("/booking/shifts/template", h.Booking.ShiftTemplate)
		admin.POST("/booking/shifts/import", h.Booking.ImportShifts)
		admin.GET("/booking/shifts/export", h.Booking.ExportShifts)
		admin.GET("/booking/orders", h.Booking.AdminOrders)
		admin.POST("/booking/orders/:id/confirm", h.Booking.Confirm)
		admin.POST("/booking/orders/:id/done", h.Booking.Done)
		admin.POST("/booking/orders/:id/cancel", h.Booking.Cancel)
		admin.GET("/booking/stats", h.Booking.Stats)
	}

	// ---------- 托管前端静态文件（存在 ./web 即生效，单端口即可访问前后端） ----------
	{
		if dir := "./web"; dirExists(dir) {
			r.Static("/assets", filepath.Join(dir, "assets"))
			r.StaticFile("/favicon.ico", filepath.Join(dir, "favicon.ico"))
			r.NoRoute(func(c *gin.Context) {
				path := c.Request.URL.Path
				if strings.HasPrefix(path, base) || strings.HasPrefix(path, "/uploads") {
					response.Fail(c, apperr.NotFound("接口不存在"))
					return
				}
				// 静态资源缺失必须返回 404：否则浏览器把 index.html(html) 当成 js/css 解析，
				// 发版后仍开着旧页面的客户端会「页面空白/内容区为空」且没有任何提示
				if strings.HasPrefix(path, "/assets/") {
					c.String(404, "asset not found")
					return
				}
				c.File(filepath.Join(dir, "index.html"))
			})
		} else {
			// 没有前端产物时给出可定位的提示，而不是干巴巴的 404
			r.NoRoute(func(c *gin.Context) {
				path := c.Request.URL.Path
				if strings.HasPrefix(path, base) || strings.HasPrefix(path, "/uploads") {
					response.Fail(c, apperr.NotFound("接口不存在"))
					return
				}
				c.Data(200, "text/html; charset=utf-8", []byte(frontendMissingPage))
			})
		}
	}

	return r
}

const frontendMissingPage = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><title>前端未部署 - 企业内部表单中心</title>
<style>body{font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:#f4f6fb;margin:0;padding:48px;color:#1f2937}
.card{max-width:720px;margin:0 auto;background:#fff;border-radius:14px;padding:28px 32px;box-shadow:0 10px 30px rgba(20,60,130,.1)}
h1{font-size:20px;margin:0 0 12px;color:#2563eb}code{background:#f1f5f9;padding:2px 6px;border-radius:5px;font-size:13px}
li{margin:6px 0;line-height:1.7}</style></head>
<body><div class="card"><h1>后端已启动，但没有找到前端静态文件</h1>
<p>当前 Go 服务的工作目录下没有 <code>web/</code> 目录，所以页面无法加载（这就是刚才看到的 404）。</p>
<ol><li>构建前端：<code>cd frontend &amp;&amp; pnpm install &amp;&amp; pnpm build</code></li>
<li>把产物复制到后端工作目录：<code>cp -r frontend/dist/* backend/web/</code>（Windows：<code>Copy-Item dist\* ..\backend\web -Recurse -Force</code>）</li>
<li>确认服务工作目录就是包含 <code>web/</code> 的那一层（systemd 的 <code>WorkingDirectory</code>），然后重启服务</li>
<li>或者改用 Nginx 托管 <code>dist</code> 并反代 <code>/api</code>（见 docs/部署运维.md 方案 B）</li></ol>
<p>自检接口：<code>/healthz</code> 或 <code>/api/healthz</code> 返回里的 <code>web</code> 字段应为 <code>true</code>。</p>
</div></body></html>`

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
