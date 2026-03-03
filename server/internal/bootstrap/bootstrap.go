package bootstrap

import (
	"saas-bake/server/internal/app"
	"saas-bake/server/internal/config"
	"saas-bake/server/internal/router"
)

func NewApp() (*app.App, error) {
	cfg := config.Load()
	r := router.New(cfg)
	return &app.App{Engine: r, Addr: cfg.Addr()}, nil
}
