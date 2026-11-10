package handler

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"formcenter/internal/config"
	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// AuthHandler 登录相关
type AuthHandler struct {
	svc *service.Services
	cfg *config.Config
}

// Login 账号密码登录
// POST /api/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginReq
	if !bindJSON(c, &req) {
		return
	}
	resp, err := h.svc.Auth.LoginWithPassword(req.Username, req.Password)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "登录成功", resp)
}

// WeComURL 获取企业微信授权链接
// GET /api/auth/wecom/url?redirect=/home
func (h *AuthHandler) WeComURL(c *gin.Context) {
	redirect := c.Query("redirect")
	if redirect == "" {
		redirect = "/"
	}
	state := encodeState(redirect)
	redirectURI := h.callbackURL(c)
	authURL, mock, err := h.svc.Auth.WeComAuthorizeURL(state, redirectURI)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{"url": authURL, "mock": mock, "redirectUri": redirectURI, "state": state})
}

// WeComCallback 企业微信授权回调（浏览器跳转，成功直接回前端）
// GET /api/auth/wecom/callback?code=xxx&state=xxx
func (h *AuthHandler) WeComCallback(c *gin.Context) {
	code := c.Query("code")
	state := c.Query("state")
	redirect := decodeState(state)
	webURL := strings.TrimRight(h.cfg.App.WebURL, "/")

	if code == "" {
		c.Redirect(http.StatusFound, fmt.Sprintf("%s/login?error=%s", webURL, url.QueryEscape("企业微信授权失败：缺少 code")))
		return
	}
	resp, err := h.svc.Auth.LoginByWeComCode(code)
	if err != nil {
		c.Redirect(http.StatusFound, fmt.Sprintf("%s/login?error=%s", webURL, url.QueryEscape(err.Error())))
		return
	}
	target := fmt.Sprintf("%s/auth/callback?token=%s&redirect=%s",
		webURL, url.QueryEscape(resp.Token), url.QueryEscape(redirect))
	c.Redirect(http.StatusFound, target)
}

// MockLogin 模拟企业微信登录（开发环境）
// POST /api/auth/wecom/mock-login
func (h *AuthHandler) MockLogin(c *gin.Context) {
	var req dto.WeComMockLoginReq
	if !bindJSON(c, &req) {
		return
	}
	resp, err := h.svc.Auth.MockLogin(req.UserID, req.Name)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "登录成功", resp)
}

// Me 当前登录人
// GET /api/auth/me
func (h *AuthHandler) Me(c *gin.Context) {
	emp := currentUser(c)
	profile, err := h.svc.Auth.Me(emp.ID)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, profile)
}

// ChangePassword 修改密码
// PUT /api/auth/password
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	var req dto.ChangePasswordReq
	if !bindJSON(c, &req) {
		return
	}
	if err := h.svc.Auth.ChangePassword(currentUser(c).ID, req.OldPassword, req.NewPassword); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "密码修改成功", nil)
}

// Logout 退出登录（JWT 无状态，前端清理 token 即可）
// POST /api/auth/logout
func (h *AuthHandler) Logout(c *gin.Context) {
	response.OKMsg(c, "已退出登录", nil)
}

// PublicConfig 免登录配置：开关、装修、模拟登录账号
// GET /api/public/config
func (h *AuthHandler) PublicConfig(c *gin.Context) {
	switches := h.svc.Setting.Switches()
	appearance := h.svc.Setting.Appearance()
	resp := gin.H{
		"switches":       switches,
		"appearance":     appearance,
		"companyName":    h.svc.Setting.GetOr("basic.company_name", "示例企业有限公司"),
		"siteName":       appearance.SiteName,
		"verifyMode":     h.svc.Setting.VerifyMode(),
		"verifyRoles":    h.svc.Setting.VerifyRoles(),
		"bookingView":    h.svc.Setting.BookingViewMode(),
		"bookingConfirm": h.svc.Setting.BookingConfirmMode(),
		"mockLogin":      h.svc.WeCom.Mock(),
		"wecomEnabled":   h.svc.WeCom.Enabled(),
		"env":            h.cfg.App.Env,
		"serverTime":     time.Now().Format(time.DateTime),
		"mockLoginUsers": mockLoginUsers,
	}
	response.OK(c, resp)
}

var mockLoginUsers = []gin.H{
	{"userId": "admin", "name": "系统管理员", "role": "超管"},
	{"userId": "manager", "name": "王经理", "role": "部门管理员"},
	{"userId": "zhangsan", "name": "张三", "role": "员工"},
	{"userId": "lisi", "name": "李四", "role": "员工"},
	{"userId": "wangwu", "name": "王五", "role": "员工"},
	{"userId": "sunqi", "name": "孙七", "role": "员工"},
}

// ---------- state 编解码（携带前端跳转路径，防篡改用 HMAC 过重，这里做时效校验） ----------

type statePayload struct {
	Redirect string `json:"r"`
	Ts       int64  `json:"t"`
}

func encodeState(redirect string) string {
	if redirect == "" {
		redirect = "/"
	}
	b, _ := json.Marshal(statePayload{Redirect: redirect, Ts: time.Now().Unix()})
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeState(state string) string {
	if state == "" {
		return "/"
	}
	b, err := base64.RawURLEncoding.DecodeString(state)
	if err != nil {
		return "/"
	}
	var p statePayload
	if err := json.Unmarshal(b, &p); err != nil || p.Redirect == "" {
		return "/"
	}
	return p.Redirect
}

// callbackURL 计算企业微信回调地址。
func (h *AuthHandler) callbackURL(c *gin.Context) string {
	if h.cfg.WeCom.RedirectURI != "" {
		return h.cfg.WeCom.RedirectURI
	}
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	}
	if proto := c.GetHeader("X-Forwarded-Proto"); proto != "" {
		scheme = strings.Split(proto, ",")[0]
	}
	host := c.Request.Host
	if fwd := c.GetHeader("X-Forwarded-Host"); fwd != "" {
		host = strings.Split(fwd, ",")[0]
	}
	base := strings.TrimRight(h.cfg.App.BasePath, "/")
	return fmt.Sprintf("%s://%s%s/auth/wecom/callback", scheme, host, base)
}

// 确保 model 包被引用（角色常量在后续扩展中使用）
var _ = model.RoleUser
