package config

import (
	"fmt"
	"os"
)

type Config struct {
	AppName   string
	Port      string
	AllowCors bool
}

func Load() Config {
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	name := os.Getenv("APP_NAME")
	if name == "" {
		name = "saas-bake-api"
	}
	allowCors := os.Getenv("ALLOW_CORS") != "false"
	return Config{AppName: name, Port: port, AllowCors: allowCors}
}

func (c Config) Addr() string {
	return fmt.Sprintf(":%s", c.Port)
}
