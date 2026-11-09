package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/jwtutil"
	"formcenter/internal/pkg/response"
	"formcenter/internal/repository"
)

const ctxEmployee = "ctx.employee"

// Auth 解析 JWT 并把当前登录人放入上下文。
func Auth(jwtMgr *jwtutil.Manager, repos *repository.Repos) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := ""
		if h := c.GetHeader("Authorization"); h != "" {
			if strings.HasPrefix(strings.ToLower(h), "bearer ") {
				token = strings.TrimSpace(h[7:])
			} else {
				token = strings.TrimSpace(h)
			}
		}
		// 兼容导出下载等无法设置 Header 的场景
		if token == "" {
			token = c.Query("token")
		}
		if token == "" {
			response.Fail(c, apperr.Unauthorized("请先登录"))
			return
		}
		claims, err := jwtMgr.Parse(token)
		if err != nil {
			response.Fail(c, apperr.Unauthorized("登录已过期，请重新登录"))
			return
		}
		emp, err := repos.Employee.FindByID(claims.EmployeeID)
		if err != nil {
			response.Fail(c, apperr.Unauthorized("账号不存在或已删除"))
			return
		}
		if emp.Status != model.StatusEnabled {
			response.Fail(c, apperr.Forbidden("账号已被停用，请联系管理员"))
			return
		}
		c.Set(ctxEmployee, emp)
		c.Next()
	}
}

// CurrentEmployee 取出当前登录人。
func CurrentEmployee(c *gin.Context) *model.Employee {
	v, ok := c.Get(ctxEmployee)
	if !ok {
		return nil
	}
	emp, _ := v.(*model.Employee)
	return emp
}

// RequireAdmin 需要后台权限（管理员/部门管理员/超管）。
func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		emp := CurrentEmployee(c)
		if emp == nil || !emp.IsAdminLike() {
			response.Fail(c, apperr.Forbidden("需要管理员权限"))
			return
		}
		c.Next()
	}
}

// RequireSuperAdmin 需要超级管理员。
func RequireSuperAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		emp := CurrentEmployee(c)
		if emp == nil || !emp.IsSuperAdmin() {
			response.Fail(c, apperr.Forbidden("需要超级管理员权限"))
			return
		}
		c.Next()
	}
}

// CORS 跨域（企业微信 H5 + 独立网页共用一套接口）。
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin == "" {
			origin = "*"
		}
		c.Header("Access-Control-Allow-Origin", origin)
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin,Content-Type,Authorization,X-Requested-With,Accept")
		c.Header("Access-Control-Expose-Headers", "Content-Disposition")
		c.Header("Access-Control-Max-Age", "86400")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

// Audit 后台写操作审计日志。
func Audit(repos *repository.Repos) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		m := c.Request.Method
		if m != "POST" && m != "PUT" && m != "PATCH" && m != "DELETE" {
			return
		}
		if c.Writer.Status() >= 400 {
			return
		}
		emp := CurrentEmployee(c)
		if emp == nil {
			return
		}
		module, action := parseAction(c.FullPath(), m)
		log := &model.OperationLog{
			EmployeeID: emp.ID, EmployeeName: emp.Name,
			Module: module, Action: action,
			Target: c.Request.URL.Path,
			Detail: c.Request.URL.RawQuery,
			IP:     c.ClientIP(),
		}
		if err := repos.Log.Create(log); err != nil {
			_ = err
		}
	}
}

func parseAction(path, method string) (module, action string) {
	module = "系统"
	switch {
	case strings.Contains(path, "/org/"):
		module = "组织架构"
	case strings.Contains(path, "/stores"):
		module = "门店管理"
	case strings.Contains(path, "/forms"):
		module = "表单管理"
	case strings.Contains(path, "/submissions"):
		module = "提交记录"
	case strings.Contains(path, "/settings"):
		module = "系统设置"
	case strings.Contains(path, "/upload"):
		module = "文件上传"
	}
	switch method {
	case "POST":
		action = "新增"
	case "PUT", "PATCH":
		action = "修改"
	case "DELETE":
		action = "删除"
	default:
		action = method
	}
	return module, action
}

// Timeout 请求超时保护（导出等长任务）。
func Timeout(d time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		done := make(chan struct{})
		go func() {
			defer close(done)
			c.Next()
		}()
		select {
		case <-done:
		case <-time.After(d):
			c.AbortWithStatusJSON(504, gin.H{"code": 50400, "message": "请求超时，请稍后重试"})
		}
	}
}
