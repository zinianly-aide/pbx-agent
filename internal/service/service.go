package service

import (
	"context"
	"github.com/kardianos/service"
	"github.com/zinianly-aide/pbx-agent/internal/app"
	"github.com/zinianly-aide/pbx-agent/internal/config"
)

type program struct {
	cfg    config.Config
	cancel context.CancelFunc
}

func (p *program) Start(s service.Service) error {
	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	go func() { _ = app.New(p.cfg).Run(ctx) }()
	return nil
}
func (p *program) Stop(s service.Service) error {
	if p.cancel != nil {
		p.cancel()
	}
	return nil
}
func Control(cfg config.Config, action string) error {
	svcConfig := &service.Config{Name: cfg.Agent.Name, DisplayName: "PBX Log Agent", Description: "Tails PBX CDR logs and publishes JSON records."}
	s, err := service.New(&program{cfg: cfg}, svcConfig)
	if err != nil {
		return err
	}
	if action == "" {
		return s.Run()
	}
	return service.Control(s, action)
}
