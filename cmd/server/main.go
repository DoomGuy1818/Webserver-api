package main

import (
	"webServer/internal/app"
	"webServer/internal/config"
)

func main() {
	cfg := config.MustLoad()

	application := app.New(cfg.Port, cfg.Dsn)

	if err := application.Run(); err != nil {
		panic(err)
	}
}
