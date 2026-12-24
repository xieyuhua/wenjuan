package handler

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"formcenter/internal/config"
	"formcenter/internal/dto"
	"formcenter/internal/pkg/response"
	"formcenter/internal/service"
)

// SettingHandler 系统设置 + 装修
type SettingHandler struct {
	svc *service.Services
	cfg *config.Config
}

// All 全部设置（含开关、装修）
// GET /api/admin/settings
func (h *SettingHandler) All(c *gin.Context) {
	list, err := h.svc.Setting.All()
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, gin.H{
		"settings":       list,
		"switches":       h.svc.Setting.Switches(),
		"verifyMode":     h.svc.Setting.VerifyMode(),
		"verifyRoles":    h.svc.Setting.VerifyRoles(),
		"bookingView":    h.svc.Setting.BookingViewMode(),
		"bookingConfirm": h.svc.Setting.BookingConfirmMode(),
		"appearance":     h.svc.Setting.Appearance(),
	})
}

// Update 批量更新设置项（key 需带分组前缀）
// PUT /api/admin/settings
func (h *SettingHandler) Update(c *gin.Context) {
	var req dto.SettingsUpdateReq
	if !bindJSON(c, &req) {
		return
	}
	group := req.Group
	if group == "" {
		group = service.GroupBasic
	}
	if err := h.svc.Setting.Update(group, req.Items, currentUser(c).ID); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "设置已保存", gin.H{
		"switches":       h.svc.Setting.Switches(),
		"verifyMode":     h.svc.Setting.VerifyMode(),
		"verifyRoles":    h.svc.Setting.VerifyRoles(),
		"bookingView":    h.svc.Setting.BookingViewMode(),
		"bookingConfirm": h.svc.Setting.BookingConfirmMode(),
		"appearance":     h.svc.Setting.Appearance(),
	})
}

// UpdateSwitch 单个全局开关
// PUT /api/admin/settings/switch
func (h *SettingHandler) UpdateSwitch(c *gin.Context) {
	var req struct {
		Key   string `json:"key" binding:"required"`
		Value *bool  `json:"value" binding:"required"`
	}
	if !bindJSON(c, &req) {
		return
	}
	items := []dto.SettingItem{{Key: req.Key, Value: strconv.FormatBool(*req.Value)}}
	if err := h.svc.Setting.Update(service.GroupSwitch, items, currentUser(c).ID); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "开关已更新", gin.H{"switches": h.svc.Setting.Switches()})
}

// UpdateAppearance 装修保存
// PUT /api/admin/settings/appearance
func (h *SettingHandler) UpdateAppearance(c *gin.Context) {
	var req dto.Appearance
	if !bindJSON(c, &req) {
		return
	}
	items := []dto.SettingItem{
		{Key: "appearance.site_name", Value: req.SiteName},
		{Key: "appearance.logo_url", Value: req.LogoURL},
		{Key: "appearance.theme_color", Value: req.ThemeColor},
		{Key: "appearance.banner_url", Value: req.BannerURL},
		{Key: "appearance.notice", Value: req.Notice},
		{Key: "appearance.footer_text", Value: req.FooterText},
		{Key: "appearance.card_columns", Value: strconv.Itoa(req.CardColumns)},
		{Key: "appearance.card_radius", Value: strconv.Itoa(req.CardRadius)},
		{Key: "appearance.bg_color", Value: req.BgColor},
		{Key: "appearance.show_notice", Value: strconv.FormatBool(req.ShowNotice)},
		{Key: "appearance.show_search", Value: strconv.FormatBool(req.ShowSearch)},
		{Key: "appearance.home_title", Value: req.HomeTitle},
		{Key: "appearance.home_subtitle", Value: req.HomeSubtitle},
	}
	if err := h.svc.Setting.Update(service.GroupAppearance, items, currentUser(c).ID); err != nil {
		response.Fail(c, err)
		return
	}
	response.OKMsg(c, "装修配置已生效", h.svc.Setting.Appearance())
}
