package service

import (
	"formcenter/internal/config"
	"formcenter/internal/pkg/jwtutil"
	"formcenter/internal/repository"
)

// Services 服务容器，统一装配依赖（handler 只依赖该容器）。
type Services struct {
	Setting    *SettingService
	WeCom      WeComClient
	Auth       *AuthService
	Org        *OrgService
	Store      *StoreService
	Form       *FormService
	Submission *SubmissionService
	Export     *ExportService
	Upload     *UploadService
	Import     *ImportService
	Log        *LogService
}

// New 组装全部服务。
func New(repos *repository.Repos, cfg *config.Config, jwtMgr *jwtutil.Manager) *Services {
	setting := NewSettingService(repos.Setting)
	wecom := NewWeComClient(cfg)

	org := NewOrgService(repos, cfg, wecom)
	auth := NewAuthService(repos, cfg, jwtMgr, setting, wecom, org)
	store := NewStoreService(repos, org)
	form := NewFormService(repos, setting)
	submission := NewSubmissionService(repos, setting, org, form)
	export := NewExportService(repos, cfg, setting, org)
	upload := NewUploadService(repos, cfg)
	importSvc := NewImportService(repos, org)
	logSvc := NewLogService(repos.Log)

	return &Services{
		Setting:    setting,
		WeCom:      wecom,
		Auth:       auth,
		Org:        org,
		Store:      store,
		Form:       form,
		Submission: submission,
		Export:     export,
		Upload:     upload,
		Import:     importSvc,
		Log:        logSvc,
	}
}
