package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"formcenter/internal/bootstrap"
	"formcenter/internal/config"
	"formcenter/internal/router"
	"formcenter/internal/version"
)

func main() {
	cfgPath := flag.String("c", "configs/config.yaml", "配置文件路径")
	showVersion := flag.Bool("v", false, "打印版本号后退出")
	flag.Parse()

	if *showVersion {
		fmt.Println(version.Version)
		return
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	app, err := bootstrap.New(cfg)
	if err != nil {
		log.Fatalf("启动失败: %v", err)
	}
	defer func() { _ = app.Close() }()

	engine := router.New(app)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.App.Port),
		Handler:           engine,
		ReadHeaderTimeout: 15 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      180 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	go func() {
		log.Printf("======================================================")
		log.Printf(" %s 已启动（版本 %s）", cfg.App.Name, version.Version)
		log.Printf(" 环境: %s   数据库: %s   端口: %d", cfg.App.Env, cfg.Database.Driver, cfg.App.Port)
		log.Printf(" 接口: http://localhost:%d%s  健康检查: /healthz", cfg.App.Port, cfg.App.BasePath)
		log.Printf(" 企业微信登录: %v (mock=%v)", app.Services.WeCom.Enabled(), app.Services.WeCom.Mock())
		log.Printf("======================================================")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("服务启动失败: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("正在关闭服务...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("服务关闭异常: %v", err)
	}
	log.Println("服务已退出")
}
