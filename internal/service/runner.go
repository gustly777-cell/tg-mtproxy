package service

import (
	"log"
	"tg-mtproxy/internal/config"
	"tg-mtproxy/internal/proxy"
	"tg-mtproxy/internal/stats"

	"github.com/kardianos/service"
)

var svcCfg = &service.Config{
	Name:        "tg-mtproxy",
	DisplayName: "Telegram MTProto Proxy",
	Description: "MTProto proxy server for Telegram (https://t.me/proxy)",
}

type program struct {
	cfg *config.Config
	srv *proxy.Server
}

func (p *program) Start(_ service.Service) error {
	go func() {
		if err := p.srv.ListenAndServe(); err != nil {
			log.Println("proxy stopped:", err)
		}
	}()
	return nil
}

func (p *program) Stop(_ service.Service) error {
	p.srv.Stop()
	return nil
}

func Install() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	tracker := stats.New()
	go tracker.ServeAPI(stats.MgmtPort(cfg.Port))
	prg := &program{cfg: cfg, srv: proxy.NewServer(cfg, tracker, false)}
	svc, err := service.New(prg, svcCfg)
	if err != nil {
		return err
	}
	if err := svc.Install(); err != nil {
		return err
	}
	return svc.Start()
}

func Uninstall() error {
	prg := &program{}
	svc, err := service.New(prg, svcCfg)
	if err != nil {
		return err
	}
	_ = svc.Stop()
	return svc.Uninstall()
}

// RunAsService is called when the binary is started by the OS service manager.
func RunAsService() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	tracker := stats.New()
	go tracker.ServeAPI(stats.MgmtPort(cfg.Port))
	prg := &program{cfg: cfg, srv: proxy.NewServer(cfg, tracker, false)}
	svc, err := service.New(prg, svcCfg)
	if err != nil {
		return err
	}
	return svc.Run()
}
