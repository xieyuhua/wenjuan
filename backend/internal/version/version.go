package version

// Version 版本号：由打包脚本通过
// -ldflags "-X formcenter/internal/version.Version=v1.2.3" 注入，
// 未注入时为 dev。
var Version = "dev"
