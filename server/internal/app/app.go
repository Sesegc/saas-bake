package app

import "github.com/gin-gonic/gin"

type App struct {
	Engine *gin.Engine
	Addr   string
}

func (a *App) Run() error {
	return a.Engine.Run(a.Addr)
}
