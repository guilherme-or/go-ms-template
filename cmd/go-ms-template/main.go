package main

import (
	"fmt"
	"go-ms-template/internal/app/service"
	"go-ms-template/internal/config"
	"go-ms-template/internal/infra/repository"
	"go-ms-template/internal/infra/telemetry/log"
	"go-ms-template/internal/interface/http"
	"go-ms-template/internal/interface/http/handler"
	"log/slog"
	"time"
)

var (
	name, version string
	groups        []http.HandlerGroup
)
var start = time.Now()

func main() {
	setup()
	inject()
	run()
}

func setup() {
	config.Load(name, version)
	log.Load(config.G.Debug)
}

func inject() {
	// repositories
	inMemoryUserRepo := repository.InMemoryUserRepository()

	// services
	userService := service.NewUserService(inMemoryUserRepo)

	// handler groups
	groups = []http.HandlerGroup{
		handler.NewHealthCheckHandler(),
		handler.NewUserHandler(userService),
	}

	slog.Info(fmt.Sprintf("%s (%s) loaded in in %s", config.G.App.Name, config.G.App.Version, time.Since(start).String()))
}

func run() {
	e := http.EchoEngine()

	// Dynamically register routes from all handler groups
	for _, g := range groups {
		g.RegisterRoutes(e)
	}

	addr := fmt.Sprintf(":%d", config.G.Server.Port)
	slog.Info(fmt.Sprintf(`Starting server on "%s"`, addr))
	e.Logger.Fatal(e.Start(addr))
}
