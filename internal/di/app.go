package di

import (
	"context"
	"dns-service/internal/application"
	"dns-service/internal/http/handlers"
	"dns-service/internal/repository/fileRepository"
	"errors"
	"fmt"
	"net/http"
	"os"
)

type App struct {
	handler *handlers.ServerHandler
	service handlers.DnsService
	repo    application.Repository
	server  *http.Server
}

func NewApp() (*App, error) {
	resolvPath := os.Getenv("RESOLV_CONF_PATH")
	if resolvPath == "" {
		resolvPath = "/etc/resolv.conf"
	}
	repo := fileRepository.NewFileRepo("/Users/aleksandrskoblin/baba.txt")

	service, err := application.NewDnsService(repo)
	if err != nil {
		return nil, fmt.Errorf("creating dns service: %w", err)
	}

	handler, err := handlers.NewServerHandler(service)
	if err != nil {
		return nil, fmt.Errorf("creating handler: %w", err)
	}

	app := &App{
		handler: handler,
		service: service,
		repo:    repo,
	}

	app.server = &http.Server{
		Addr:    "localhost:8080",
		Handler: app.routes(),
	}

	return app, nil
}

func (a *App) Run(ctx context.Context) error {
	err := a.server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("starting http server: %w", err)
	}

	return nil
}

func (a *App) Shutdown(ctx context.Context) error {
	if err := a.server.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutting down http server: %w", err)
	}

	return nil
}

func (a *App) routes() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /dns", a.handler.Create)
	mux.HandleFunc("GET /dns", a.handler.GetAll)
	mux.HandleFunc("GET /dns/{ip}", a.handler.Get)
	mux.HandleFunc("DELETE /dns/{ip}", a.handler.Delete)

	return mux
}
