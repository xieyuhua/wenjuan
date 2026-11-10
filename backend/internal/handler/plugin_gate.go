package handler

import (
	"strings"

	"formcenter/internal/model"
)

// ServiceModuleOfPath 把请求路径映射到插件模块标识；返回空表示不受模块权限约束。
// 约定：一个模块的接口都挂在固定前缀下（表单中心 = forms / submissions / verify …）。
func ServiceModuleOfPath(p string) string {
	p = strings.TrimSpace(p)
	if i := strings.Index(p, "/api/"); i >= 0 {
		p = p[i+len("/api"):]
	}
	p = strings.TrimPrefix(p, "/")
	seg := strings.SplitN(p, "/", 2)[0]

	switch seg {
	case "forms", "submissions", "verify", "my", "plugins":
		// /my/submissions 属于表单中心；/plugins 自身不做模块校验（否则停用后无法恢复）
		if seg == "plugins" {
			return ""
		}
		return model.PluginKeyForm
	case "booking":
		return model.PluginKeyBooking
	case "admin":
		if len(p) <= len(seg) {
			return ""
		}
		rest := strings.SplitN(strings.TrimPrefix(p, "admin/"), "/", 2)[0]
		switch rest {
		case "forms", "submissions", "export", "stats", "form-field-types":
			return model.PluginKeyForm
		case "booking":
			return model.PluginKeyBooking
		}
		return ""
	}
	return ""
}
