package database

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"formcenter/internal/config"
	"formcenter/internal/model"
)

// Open 按配置创建数据库连接：开发 sqlite / 生产 mysql。
func Open(cfg *config.Config) (*gorm.DB, error) {
	logLevel := logger.Info
	switch cfg.Database.LogLevel {
	case "silent":
		logLevel = logger.Silent
	case "error":
		logLevel = logger.Error
	case "warn":
		logLevel = logger.Warn
	}

	gormCfg := &gorm.Config{
		Logger:                                   logger.Default.LogMode(logLevel),
		DisableForeignKeyConstraintWhenMigrating: true,
		NowFunc:                                  func() time.Time { return time.Now().Local() },
	}

	var dialector gorm.Dialector
	switch cfg.Database.Driver {
	case "mysql":
		dialector = mysql.Open(cfg.Database.DSN)
	case "sqlite":
		dsn := cfg.Database.DSN
		if dir := filepath.Dir(dsn); dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, fmt.Errorf("创建 sqlite 目录失败: %w", err)
			}
		}
		// 纯 Go 驱动，无需 cgo；开启 WAL + busy_timeout 提升并发读写稳定性
		sep := "?"
		for _, c := range dsn {
			if c == '?' {
				sep = "&"
				break
			}
		}
		dsn = dsn + sep + "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
		dialector = sqlite.Open(dsn)
	default:
		return nil, fmt.Errorf("不支持的数据库驱动: %s", cfg.Database.Driver)
	}

	db, err := gorm.Open(dialector, gormCfg)
	if err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	maxOpen := cfg.Database.MaxOpen
	if maxOpen <= 0 {
		maxOpen = 100
	}
	maxIdle := cfg.Database.MaxIdle
	if maxIdle <= 0 {
		maxIdle = 10
	}
	if cfg.Database.Driver == "sqlite" {
		// sqlite 写入串行化，连接数限制为 1 可彻底避免 database is locked
		maxOpen, maxIdle = 1, 1
	}
	sqlDB.SetMaxOpenConns(maxOpen)
	sqlDB.SetMaxIdleConns(maxIdle)
	sqlDB.SetConnMaxLifetime(time.Hour)

	log.Printf("[db] 已连接 %s 数据库", cfg.Database.Driver)
	return db, nil
}

// AutoMigrate 自动建表 / 升级表结构。
func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.Department{},
		&model.Employee{},
		&model.Store{},
		&model.Form{},
		&model.FormSubmission{},
		&model.Setting{},
		&model.OperationLog{},
		&model.Attachment{},
		&model.WorkbenchCategory{},
		&model.WorkbenchApp{},
		&model.PluginModule{},
		&model.BookingShift{},
		&model.BookingOrder{},
	)
}
