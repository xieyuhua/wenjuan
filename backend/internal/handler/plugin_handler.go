package handler

import (
	"github.com/gin-gonic/gin"

	"formcenter/internal/dto"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// PluginHandler 插件模块管理
type PluginHandler struct {
	svc *service.Services
}

// Modules 员工端可见模块
// GET /api/plugins
func (h *PluginHandler) Modules(c *gin.Context) {
	emp := currentUser(c)
	if emp == nil {
		response.Fail(c, apperr.Unauthorized("登录状态已失效"))
		return
	}
	list, err := h.svc.Plugin.Modules(emp)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"list": list})
}

// AdminList 后台模块列表
// GET /api/admin/plugins
func (h *PluginHandler) AdminList(c *gin.Context) {
	list, err := h.svc.Plugin.AdminList()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"list": list})
}

// Update 修改模块（启停 / 可见范围 / 名称图标）
// PUT /api/admin/plugins/:id
func (h *PluginHandler) Update(c *gin.Context) {
	id, ok := pathID(c)
	if !ok {
		return
	}
	var req dto.PluginReq
	if !bindJSON(c, &req) {
		return
	}
	m, err := h.svc.Plugin.Update(id, req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "模块已更新", m)
}

// Gate 按请求路径判断所属插件模块并校验权限（挂在已登录分组上）。
func (h *PluginHandler) Gate() gin.HandlerFunc {
	return func(c *gin.Context) {
		key := ServiceModuleOfPath(c.Request.URL.Path)
		if key == "" {
			c.Next()
			return
		}
		emp := currentUser(c)
		if ok, reason := h.svc.Plugin.Check(emp, key); !ok {
			response.Fail(c, apperr.Forbidden("%s", reason))
			return
		}
		c.Next()
	}
}
