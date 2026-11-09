package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config 全局配置。结构按业务域划分，便于 smap 环境变量覆盖。
type Config struct {
	App      AppConfig      `yaml:"app"`
	Database DatabaseConfig `yaml:"database"`
	JWT      JWTConfig      `yaml:"jwt"`
	WeCom    WeComConfig    `yaml:"wecom"`
	Export   ExportConfig   `yaml:"export"`
}

type AppConfig struct {
	Name      string `yaml:"name"`
	Env       string `yaml:"env"`
	Port      int    `yaml:"port"`
	BasePath  string `yaml:"base_path"`
	UploadDir string `yaml:"upload_dir"`
	WebURL    string `yaml:"web_url"`
}

type DatabaseConfig struct {
	Driver      string `yaml:"driver"`
	DSN         string `yaml:"dsn"`
	MaxIdle     int    `yaml:"max_idle_conns"`
	MaxOpen     int    `yaml:"max_open_conns"`
	LogLevel    string `yaml:"log_level"`
	AutoMigrate bool   `yaml:"auto_migrate"`
	Seed        bool   `yaml:"seed"`
}

type JWTConfig struct {
	Secret      string `yaml:"secret"`
	ExpireHours int    `yaml:"expire_hours"`
	Issuer      string `yaml:"issuer"`
}

type WeComConfig struct {
	CorpID      string `yaml:"corp_id"`
	AgentID     string `yaml:"agent_id"`
	Secret      string `yaml:"secret"`
	EnableMock  bool   `yaml:"enable_mock"`
	RedirectURI string `yaml:"redirect_uri"`
}

type ExportConfig struct {
	MaxRows int `yaml:"max_rows"`
}

// Default 返回可运行的默认配置（sqlite + mock 登录）。
func Default() *Config {
	return &Config{
		App: AppConfig{
			Name:      "企业内部表单中心",
			Env:       "dev",
			Port:      8070,
			BasePath:  "/api",
			UploadDir: "./data/uploads",
			WebURL:    "http://localhost:5173",
		},
		Database: DatabaseConfig{
			Driver:      "sqlite",
			DSN:         "./data/formcenter.db",
			MaxIdle:     10,
			MaxOpen:     100,
			LogLevel:    "info",
			AutoMigrate: true,
			Seed:        true,
		},
		JWT: JWTConfig{
			Secret:      "please-change-this-secret-in-production",
			ExpireHours: 24,
			Issuer:      "form-center",
		},
		WeCom: WeComConfig{
			EnableMock: true,
		},
		Export: ExportConfig{MaxRows: 20000},
	}
}

// Load 读取配置文件（可为空）后应用环境变量覆盖。
func Load(path string) (*Config, error) {
	cfg := Default()
	if path != "" {
		if _, err := os.Stat(path); err == nil {
			b, err := os.ReadFile(path)
			if err != nil {
				return nil, fmt.Errorf("读取配置文件失败: %w", err)
			}
			if err := yaml.Unmarshal(b, cfg); err != nil {
				return nil, fmt.Errorf("解析配置文件失败: %w", err)
			}
		}
	}
	cfg.applyEnv()
	if err := cfg.normalize(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) applyEnv() {
	setStr := func(env string, target *string) {
		if v, ok := os.LookupEnv(env); ok && strings.TrimSpace(v) != "" {
			*target = strings.TrimSpace(v)
		}
	}
	setInt := func(env string, target *int) {
		if v, ok := os.LookupEnv(env); ok {
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
				*target = n
			}
		}
	}
	setBool := func(env string, target *bool) {
		if v, ok := os.LookupEnv(env); ok {
			if b, err := strconv.ParseBool(strings.TrimSpace(v)); err == nil {
				*target = b
			}
		}
	}

	setStr("APP_ENV", &c.App.Env)
	setStr("APP_NAME", &c.App.Name)
	setInt("APP_PORT", &c.App.Port)
	setStr("APP_BASE_PATH", &c.App.BasePath)
	setStr("UPLOAD_DIR", &c.App.UploadDir)
	setStr("WEB_URL", &c.App.WebURL)

	setStr("DB_DRIVER", &c.Database.Driver)
	setStr("DB_DSN", &c.Database.DSN)
	setInt("DB_MAX_IDLE", &c.Database.MaxIdle)
	setInt("DB_MAX_OPEN", &c.Database.MaxOpen)
	setStr("DB_LOG_LEVEL", &c.Database.LogLevel)
	setBool("DB_AUTO_MIGRATE", &c.Database.AutoMigrate)
	setBool("DB_SEED", &c.Database.Seed)

	setStr("JWT_SECRET", &c.JWT.Secret)
	setInt("JWT_EXPIRE_HOURS", &c.JWT.ExpireHours)
	setStr("JWT_ISSUER", &c.JWT.Issuer)

	setStr("WECOM_CORP_ID", &c.WeCom.CorpID)
	setStr("WECOM_AGENT_ID", &c.WeCom.AgentID)
	setStr("WECOM_SECRET", &c.WeCom.Secret)
	setBool("WECOM_ENABLE_MOCK", &c.WeCom.EnableMock)
	setStr("WECOM_REDIRECT_URI", &c.WeCom.RedirectURI)

	setInt("EXPORT_MAX_ROWS", &c.Export.MaxRows)
}

func (c *Config) normalize() error {
	if c.App.Port == 0 {
		c.App.Port = 8070
	}
	if c.App.BasePath == "" {
		c.App.BasePath = "/api"
	}
	if c.JWT.ExpireHours <= 0 {
		c.JWT.ExpireHours = 24
	}
	if c.Export.MaxRows <= 0 {
		c.Export.MaxRows = 20000
	}
	c.Database.Driver = strings.ToLower(strings.TrimSpace(c.Database.Driver))
	if c.Database.Driver == "" {
		c.Database.Driver = "sqlite"
	}
	if c.Database.Driver != "sqlite" && c.Database.Driver != "mysql" {
		return fmt.Errorf("不支持的数据库驱动: %s（仅支持 sqlite / mysql）", c.Database.Driver)
	}
	// sqlite 目录自动创建
	if c.Database.Driver == "sqlite" {
		if dir := filepath.Dir(c.Database.DSN); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return fmt.Errorf("创建数据库目录失败: %w", err)
			}
		}
		if c.Database.MaxOpen <= 1 {
			c.Database.MaxOpen = 1
			c.Database.MaxIdle = 1
		}
	}
	if err := os.MkdirAll(c.App.UploadDir, 0o755); err != nil {
		return fmt.Errorf("创建上传目录失败: %w", err)
	}
	// 前端使用 hash 路由：WEB_URL 没写 # 时自动补 /#，否则企微授权回跳会落到 /auth/callback 这类不存在的前端路径
	c.App.WebURL = normalizeWebURL(c.App.WebURL)
	return nil
}

// normalizeWebURL 归一化前端访问地址（hash 路由），返回形如 http://host/# 的前缀。
func normalizeWebURL(u string) string {
	u = strings.TrimSpace(u)
	if u == "" {
		return "http://localhost:5173/#"
	}
	u = strings.TrimRight(u, "/")
	if i := strings.Index(u, "#"); i >= 0 {
		return strings.TrimRight(u[:i], "/") + "/#"
	}
	return u + "/#"
}

// IsProd 是否生产环境。
func (c *Config) IsProd() bool { return strings.EqualFold(c.App.Env, "prod") }

// MockLoginEnabled 是否允许 mock 登录（仅非生产 + 未配置企业微信 或 显式开启）。
func (c *Config) MockLoginEnabled() bool {
	if c.IsProd() {
		return false
	}
	return c.WeCom.EnableMock && c.WeCom.CorpID == ""
}
