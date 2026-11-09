package bootstrap

import (
	"log"

	"gorm.io/gorm"

	"formcenter/internal/config"
	"formcenter/internal/database"
	"formcenter/internal/handler"
	"formcenter/internal/pkg/jwtutil"
	"formcenter/internal/repository"
	"formcenter/internal/service"
)

// App 应用装配结果（依赖注入容器）
type App struct {
	Config   *config.Config
	DB       *gorm.DB
	Repos    *repository.Repos
	JWT      *jwtutil.Manager
	Services *service.Services
	Handlers *handler.Handlers
}

// New 初始化数据库、仓储、服务、处理器。
func New(cfg *config.Config) (*App, error) {
	db, err := database.Open(cfg)
	if err != nil {
		return nil, err
	}
	if cfg.Database.AutoMigrate {
		if err := database.AutoMigrate(db); err != nil {
			return nil, err
		}
		log.Println("[db] 表结构迁移完成")
	}

	repos := repository.New(db)
	jwtMgr := jwtutil.New(cfg.JWT.Secret, cfg.JWT.ExpireHours, cfg.JWT.Issuer)
	svcs := service.New(repos, cfg, jwtMgr)

	if err := svcs.Setting.EnsureDefaults(); err != nil {
		return nil, err
	}

	if cfg.Database.Seed {
		if err := database.Seed(db); err != nil {
			log.Printf("[seed] 演示数据写入失败: %v", err)
		}
	}

	return &App{
		Config:   cfg,
		DB:       db,
		Repos:    repos,
		JWT:      jwtMgr,
		Services: svcs,
		Handlers: handler.New(svcs, cfg),
	}, nil
}

// Close 释放资源。
func (a *App) Close() error {
	if a.DB == nil {
		return nil
	}
	sqlDB, err := a.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}
