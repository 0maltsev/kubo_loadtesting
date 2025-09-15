package main

import (
	"log/slog"
	"os"

	"kubo_loadtesting/config"
	"kubo_loadtesting/internal/app"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		slog.Error("cannot load config", "error", err)
		os.Exit(1)
	}
	newApplication := app.NewApp(&cfg)

	err = newApplication.StartLoadTest()
	if err != nil {
		slog.Error("", "error", err)
		os.Exit(1)
	}
	
}
