package service

import (
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/repository"
)

// 设置分组
const (
	GroupSwitch     = "switch"
	GroupAppearance = "appearance"
	GroupBasic      = "basic"
)

// 全局开关 Key（后台「系统设置」可开关）
const (
	SwitchWeComLogin    = "switch.wecom_login"    // 企业微信授权登录
	SwitchPasswordLogin = "switch.password_login" // 账号密码登录
	SwitchFormCenter    = "switch.form_center"    // 表单中心（关闭后前端不可访问表单）
	SwitchSelfView      = "switch.self_view"      // 我的提交记录
	SwitchExport        = "switch.export"         // 导出功能
	SwitchVerify        = "switch.verify"         // 核销功能
	SwitchVerifyMode    = "switch.verify_mode"    // 核销档位（角色档）：admin 仅后台 / self 本人 / peer 本人+同事 / dept 本部门及下级 / all 全部可见范围
	SwitchVerifyRoles   = "switch.verify_roles"   // 可核销他人记录的角色名单（逗号分隔），决定谁能「全部核销」
	SwitchRegister      = "switch.register"       // 员工自主注册
	SwitchOrgSync       = "switch.org_sync"       // 企业微信通讯录同步

	SwitchBookingView    = "switch.booking_view"    // 门店预约：移动端可查看范围（self 仅本人 / store 同门店）
	SwitchBookingCheckin = "switch.booking_checkin" // 门店预约：允许移动端确认到店
	SwitchBookingMode    = "switch.booking_mode"    // 门店预约：确认到店权限档位（self 本人 / store 同门店员工 / admin 仅后台）
	SwitchBookingGuest   = "switch.booking_guest"   // 门店预约：开放外部预约（免登录，填姓名 + 手机号即可）
)

// 门店预约「确认到店」档位
const (
	BookingConfirmSelf  = "self"  // 仅预约人本人
	BookingConfirmStore = "store" // 本人 + 同门店员工
	BookingConfirmAdmin = "admin" // 仅后台
)

// 门店预约「查看范围」
const (
	BookingViewSelf  = "self"  // 只看自己的预约
	BookingViewStore = "store" // 自己的 + 同门店的
)

// SettingService 系统设置与装修配置（内存缓存 + DB 持久化）
type SettingService struct {
	repo  *repository.SettingRepo
	mu    sync.RWMutex
	cache map[string]string
}

func NewSettingService(repo *repository.SettingRepo) *SettingService {
	s := &SettingService{repo: repo, cache: map[string]string{}}
	_ = s.Reload()
	return s
}

func (s *SettingService) Reload() error {
	list, err := s.repo.All()
	if err != nil {
		return err
	}
	m := make(map[string]string, len(list))
	for _, it := range list {
		m[it.Key] = it.Value
	}
	s.mu.Lock()
	s.cache = m
	s.mu.Unlock()
	return nil
}

func (s *SettingService) Get(key string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache[key]
}

func (s *SettingService) GetOr(key, def string) string {
	if v := s.Get(key); v != "" {
		return v
	}
	return def
}

func (s *SettingService) Bool(key string, def bool) bool {
	v := strings.ToLower(strings.TrimSpace(s.Get(key)))
	switch v {
	case "true", "1", "yes", "on":
		return true
	case "false", "0", "no", "off":
		return false
	}
	return def
}

func (s *SettingService) Int(key string, def int) int {
	v := strings.TrimSpace(s.Get(key))
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}

// Switches 返回全部开关状态。
func (s *SettingService) Switches() map[string]bool {
	return map[string]bool{
		"wecomLogin":     s.Bool(SwitchWeComLogin, true),
		"passwordLogin":  s.Bool(SwitchPasswordLogin, true),
		"formCenter":     s.Bool(SwitchFormCenter, true),
		"selfView":       s.Bool(SwitchSelfView, true),
		"export":         s.Bool(SwitchExport, true),
		"verify":         s.Bool(SwitchVerify, true),
		"register":       s.Bool(SwitchRegister, false),
		"orgSync":        s.Bool(SwitchOrgSync, true),
		"bookingCheckin": s.Bool(SwitchBookingCheckin, true),
		"bookingGuest":   s.Bool(SwitchBookingGuest, true),
	}
}

// VerifyMode 全局核销档位（角色档）：admin 仅后台 / self 本人 / peer 本人+同部门同事 /
// dept 本部门及下级 / all 全部可见范围。表单档只能在此基础上更严格。
func (s *SettingService) VerifyMode() string {
	v := strings.ToLower(strings.TrimSpace(s.Get(SwitchVerifyMode)))
	if model.IsValidVerifyMode(v) {
		return v
	}
	return model.VerifyModeAdmin
}

// VerifyRoles 允许核销「他人提交记录」的角色名单（默认除普通员工外都可）。
// 名单外的角色最多只能核销自己提交的记录，其它档位对它无效。
func (s *SettingService) VerifyRoles() []string {
	raw := strings.TrimSpace(s.Get(SwitchVerifyRoles))
	if raw == "" {
		raw = DefaultVerifyRoles
	}
	out := make([]string, 0, 4)
	seen := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		role := strings.ToLower(strings.TrimSpace(part))
		if role == "" || seen[role] || !model.IsValidRole(role) {
			continue
		}
		seen[role] = true
		out = append(out, role)
	}
	if len(out) == 0 {
		return strings.Split(DefaultVerifyRoles, ",")
	}
	return out
}

// RoleCanVerifyOthers 当前角色是否可核销他人提交的记录（对他人记录做角色维度判断）。
func (s *SettingService) RoleCanVerifyOthers(role string) bool {
	role = strings.ToLower(strings.TrimSpace(role))
	for _, r := range s.VerifyRoles() {
		if r == role {
			return true
		}
	}
	return false
}

// VerifyRolesText 角色名单的展示文本（逗号分隔）。
func (s *SettingService) VerifyRolesText() string { return strings.Join(s.VerifyRoles(), ",") }

// DefaultVerifyRoles 默认允许核销他人记录的角色。
const DefaultVerifyRoles = "super_admin,admin,manager"

// BookingViewMode 门店预约：移动端可查看范围（self 仅本人 / store 同门店）。
func (s *SettingService) BookingViewMode() string {
	v := strings.ToLower(strings.TrimSpace(s.Get(SwitchBookingView)))
	if v == BookingViewStore {
		return BookingViewStore
	}
	return BookingViewSelf
}

// BookingCheckinEnabled 是否允许在移动端确认到店。
func (s *SettingService) BookingCheckinEnabled() bool {
	return s.Bool(SwitchBookingCheckin, true)
}

// BookingConfirmMode 门店预约：确认到店权限档位（self 本人 / store 同门店 / admin 仅后台）。
func (s *SettingService) BookingConfirmMode() string {
	switch strings.ToLower(strings.TrimSpace(s.Get(SwitchBookingMode))) {
	case BookingConfirmStore:
		return BookingConfirmStore
	case BookingConfirmAdmin:
		return BookingConfirmAdmin
	default:
		return BookingConfirmSelf
	}
}

// BookingGuestEnabled 是否开放外部预约（免登录，填姓名 + 手机号即可）。
func (s *SettingService) BookingGuestEnabled() bool {
	return s.Bool(SwitchBookingGuest, true)
}

// Appearance 返回装修配置。
func (s *SettingService) Appearance() dto.Appearance {
	return dto.Appearance{
		SiteName:     s.GetOr("appearance.site_name", "企业内部表单中心"),
		LogoURL:      s.Get("appearance.logo_url"),
		ThemeColor:   s.GetOr("appearance.theme_color", "#1677ff"),
		BannerURL:    s.Get("appearance.banner_url"),
		Notice:       s.GetOr("appearance.notice", "欢迎使用企业内部表单中心，请及时完成待办表单填写。"),
		FooterText:   s.GetOr("appearance.footer_text", "© 企业内部表单中心"),
		CardColumns:  s.Int("appearance.card_columns", 2),
		CardRadius:   s.Int("appearance.card_radius", 16),
		BgColor:      s.GetOr("appearance.bg_color", "#f4f6fb"),
		ShowNotice:   s.Bool("appearance.show_notice", true),
		ShowSearch:   s.Bool("appearance.show_search", true),
		HomeTitle:    s.GetOr("appearance.home_title", "待办表单"),
		HomeSubtitle: s.GetOr("appearance.home_subtitle", "请选择需要填写的表单"),
	}
}

func (s *SettingService) All() ([]model.Setting, error) { return s.repo.All() }

// Update 批量更新设置。key 统一带分组前缀，例如 appearance.site_name。
func (s *SettingService) Update(group string, items []dto.SettingItem, operatorID uint64) error {
	settings := make([]model.Setting, 0, len(items))
	for _, it := range items {
		key := strings.TrimSpace(it.Key)
		if key == "" {
			return apperr.BadRequest("设置项 key 不能为空")
		}
		vt := "string"
		switch strings.ToLower(strings.TrimSpace(it.Value)) {
		case "true", "false":
			vt = "bool"
		}
		settings = append(settings, model.Setting{
			Group:     group,
			Key:       key,
			Value:     it.Value,
			ValueType: vt,
			UpdatedBy: operatorID,
		})
	}
	if err := s.repo.Upsert(settings); err != nil {
		return err
	}
	return s.Reload()
}

// UpdateGroupMap 直接按 map 更新（内部/种子数据使用）。
func (s *SettingService) UpdateGroupMap(group string, values map[string]string, operatorID uint64) error {
	items := make([]dto.SettingItem, 0, len(values))
	for k, v := range values {
		items = append(items, dto.SettingItem{Key: k, Value: v})
	}
	return s.Update(group, items, operatorID)
}

// defaults 系统默认设置。
func defaults() []model.Setting {
	boolT, boolF := "true", "false"
	return []model.Setting{
		{Group: GroupSwitch, Key: SwitchWeComLogin, Value: boolT, ValueType: "bool", Remark: "企业微信授权登录"},
		{Group: GroupSwitch, Key: SwitchPasswordLogin, Value: boolT, ValueType: "bool", Remark: "账号密码登录（后台/内部网页）"},
		{Group: GroupSwitch, Key: SwitchFormCenter, Value: boolT, ValueType: "bool", Remark: "表单中心开放"},
		{Group: GroupSwitch, Key: SwitchSelfView, Value: boolT, ValueType: "bool", Remark: "允许查看本人提交记录"},
		{Group: GroupSwitch, Key: SwitchExport, Value: boolT, ValueType: "bool", Remark: "允许导出提交数据"},
		{Group: GroupSwitch, Key: SwitchVerify, Value: boolT, ValueType: "bool", Remark: "启用核销"},
		{Group: GroupSwitch, Key: SwitchVerifyMode, Value: model.VerifyModeAdmin, ValueType: "string", Remark: "核销档位：admin 仅后台 / self 本人 / peer 本人+同事 / dept 本部门及下级 / all 全部可见范围"},
		{Group: GroupSwitch, Key: SwitchVerifyRoles, Value: DefaultVerifyRoles, ValueType: "string", Remark: "可核销他人记录的角色名单（逗号分隔），决定谁能全量核销"},
		{Group: GroupSwitch, Key: SwitchRegister, Value: boolF, ValueType: "bool", Remark: "员工自主注册"},
		{Group: GroupSwitch, Key: SwitchOrgSync, Value: boolT, ValueType: "bool", Remark: "企业微信通讯录同步"},
		{Group: GroupSwitch, Key: SwitchBookingView, Value: BookingViewStore, ValueType: "string", Remark: "门店预约移动端查看范围：self 仅本人 / store 同门店"},
		{Group: GroupSwitch, Key: SwitchBookingCheckin, Value: boolT, ValueType: "bool", Remark: "门店预约允许移动端确认到店"},
		{Group: GroupSwitch, Key: SwitchBookingMode, Value: BookingConfirmStore, ValueType: "string", Remark: "门店预约确认到店档位：self 本人 / store 同门店员工 / admin 仅后台"},
		{Group: GroupSwitch, Key: SwitchBookingGuest, Value: boolT, ValueType: "bool", Remark: "门店预约开放外部预约（免登录，填姓名 + 手机号即可）"},

		{Group: GroupAppearance, Key: "appearance.site_name", Value: "企业内部表单中心", Remark: "站点名称"},
		{Group: GroupAppearance, Key: "appearance.logo_url", Value: "", Remark: "站点 Logo"},
		{Group: GroupAppearance, Key: "appearance.theme_color", Value: "#1677ff", Remark: "主题色"},
		{Group: GroupAppearance, Key: "appearance.banner_url", Value: "", Remark: "首页 Banner 图"},
		{Group: GroupAppearance, Key: "appearance.notice", Value: "欢迎使用企业内部表单中心，请及时完成待办表单填写。", Remark: "首页公告"},
		{Group: GroupAppearance, Key: "appearance.footer_text", Value: "© 企业内部表单中心", Remark: "页脚文案"},
		{Group: GroupAppearance, Key: "appearance.card_columns", Value: "2", Remark: "首页卡片列数"},
		{Group: GroupAppearance, Key: "appearance.card_radius", Value: "16", Remark: "卡片圆角(px)"},
		{Group: GroupAppearance, Key: "appearance.bg_color", Value: "#f4f6fb", Remark: "页面背景色"},
		{Group: GroupAppearance, Key: "appearance.show_notice", Value: boolT, ValueType: "bool", Remark: "显示公告"},
		{Group: GroupAppearance, Key: "appearance.show_search", Value: boolT, ValueType: "bool", Remark: "显示搜索框"},
		{Group: GroupAppearance, Key: "appearance.home_title", Value: "待办表单", Remark: "首页标题"},
		{Group: GroupAppearance, Key: "appearance.home_subtitle", Value: "请选择需要填写的表单", Remark: "首页副标题"},

		{Group: GroupBasic, Key: "basic.company_name", Value: "示例企业有限公司", Remark: "企业名称"},
	}
}

// EnsureDefaults 补齐缺失的默认设置（幂等）。
func (s *SettingService) EnsureDefaults() error {
	existing, err := s.repo.All()
	if err != nil {
		return err
	}
	have := make(map[string]struct{}, len(existing))
	for _, it := range existing {
		have[it.Key] = struct{}{}
	}
	missing := make([]model.Setting, 0)
	for _, d := range defaults() {
		if _, ok := have[d.Key]; !ok {
			missing = append(missing, d)
		}
	}
	if len(missing) == 0 {
		return s.Reload()
	}
	if err := s.repo.Upsert(missing); err != nil {
		return err
	}
	return s.Reload()
}

// ---------- 通用小工具 ----------

var timeLayouts = []string{
	"2006-01-02 15:04:05",
	"2006-01-02T15:04:05Z07:00",
	"2006-01-02T15:04:05",
	"2006-01-02 15:04",
	"2006-01-02",
	time.RFC3339,
}

func parseTimePtr(s string) (*time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	for _, l := range timeLayouts {
		if t, err := time.ParseInLocation(l, s, time.Local); err == nil {
			return &t, nil
		}
	}
	return nil, fmt.Errorf("时间格式不正确: %s", s)
}

func parseDayStart(s string) (*time.Time, error) {
	t, err := parseTimePtr(s)
	if err != nil || t == nil {
		return nil, err
	}
	v := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.Local)
	return &v, nil
}

func parseDayEnd(s string) (*time.Time, error) {
	t, err := parseTimePtr(s)
	if err != nil || t == nil {
		return nil, err
	}
	v := time.Date(t.Year(), t.Month(), t.Day(), 23, 59, 59, 0, time.Local)
	return &v, nil
}
