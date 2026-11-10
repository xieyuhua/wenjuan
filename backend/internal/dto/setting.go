package dto

// ---------- 设置 / 装修 ----------

type SettingItem struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value"`
}

type SettingsUpdateReq struct {
	Group string        `json:"group"`
	Items []SettingItem `json:"items" binding:"required,min=1"`
}

// Appearance 装修配置
type Appearance struct {
	SiteName     string `json:"siteName"`
	LogoURL      string `json:"logoUrl"`
	ThemeColor   string `json:"themeColor"`
	BannerURL    string `json:"bannerUrl"`
	Notice       string `json:"notice"`
	FooterText   string `json:"footerText"`
	CardColumns  int    `json:"cardColumns"`
	CardRadius   int    `json:"cardRadius"`
	BgColor      string `json:"bgColor"`
	ShowNotice   bool   `json:"showNotice"`
	ShowSearch   bool   `json:"showSearch"`
	HomeTitle    string `json:"homeTitle"`
	HomeSubtitle string `json:"homeSubtitle"`
}

// Stats 后台首页统计
