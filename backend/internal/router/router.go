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

	// 静态资源：上传的图片
	r.Static("/uploads", cfg.App.UploadDir)

	h := app.Handlers
	base := strings.TrimRight(cfg.App.BasePath, "/")

	r.GET("/healthz", func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok", "env": cfg.App.Env, "db": cfg.Database.Driver,
			"time": time.Now().Format(time.DateTime)})
	})

	api := r.Group(base)

	// ---------- 免登录 ----------
	api.GET("/public/config", h.Auth.PublicConfig)
	api.POST("/auth/login", h.Auth.Login)
	api.GET("/auth/wecom/url", h.Auth.WeComURL)
	api.GET("/auth/wecom/callback", h.Auth.WeComCallback)
	api.POST("/auth/wecom/mock-login", h.Auth.MockLogin)

	// ---------- 登录后（企业微信 H5 + 外部网页共用） ----------
	auth := api.Group("")
	auth.Use(middleware.Auth(app.JWT, app.Repos))
	{
		auth.GET("/auth/me", h.Auth.Me)
		auth.POST("/auth/logout", h.Auth.Logout)
		auth.PUT("/auth/password", h.Auth.ChangePassword)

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

		// 图片上传（表单图标/图片字段）
		auth.POST("/upload", h.Upload.Upload)
	}

	// ---------- 后台管理 ----------
	admin := api.Group("/admin")
	admin.Use(middleware.Auth(app.JWT, app.Repos), middleware.RequireAdmin(), middleware.Audit(app.Repos))
	{
		admin.GET("/stats", h.Submission.Stats)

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

		// 设置 / 装修 / 日志
		admin.GET("/settings", h.Setting.All)
		admin.PUT("/settings", h.Setting.Update)
		admin.PUT("/settings/switch", h.Setting.UpdateSwitch)
		admin.PUT("/settings/appearance", h.Setting.UpdateAppearance)
		admin.GET("/logs", h.Log.List)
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
				c.File(filepath.Join(dir, "index.html"))
			})
		}
	}

	return r
}

func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}
