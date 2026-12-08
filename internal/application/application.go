// Package application runs the required components depending on the parameters.
package application

import (
	"fmt"
	"sync"

	"go.uber.org/zap"

	"github.com/ezhdanovskiy/wallets/internal/config"
	"github.com/ezhdanovskiy/wallets/internal/http"
	"github.com/ezhdanovskiy/wallets/internal/repository"
	"github.com/ezhdanovskiy/wallets/internal/service"
)

// Application contains all components of application.
type Application struct {
	log *zap.SugaredLogger
	cfg *config.Config
	svc *service.Service

	httpServer *http.Server

	stopOnce sync.Once
	stopped  chan struct{} // closed once Stop has finished shutting components down
}

// NewApplication creates and connects instances of all components required to run Application.
func NewApplication() (*Application, error) {
	cfg, err := config.NewConfig()
	if err != nil {
		return nil, fmt.Errorf("new config: %w", err)
	}

	log, err := newLogger(cfg.LogLevel, cfg.LogEncoding)
	if err != nil {
		return nil, fmt.Errorf("new logger: %w", err)
	}
	log.Debugf("cfg: %+v", cfg)

	repo, err := repository.NewRepo(log, cfg.DB)
	if err != nil {
		return nil, fmt.Errorf("new repo: %w", err)
	}

	svc := service.NewService(log, repo)

	return &Application{
		log: log,
		cfg: cfg,
		svc: svc,
		// The server is created here rather than in Run, so that Stop, called
		// from another goroutine, never races with Run and works even before Run.
		httpServer: http.NewServer(log, cfg.HttpPort, svc),
		stopped:    make(chan struct{}),
	}, nil
}

// Run runs configured components.
func (a *Application) Run() error {
	a.log.Info("Run application")

	a.log.Infof("Run HTTP server on port %v", a.cfg.HttpPort)
	err := a.httpServer.Run()
	if err != nil {
		return fmt.Errorf("HTTP server run: %w", err)
	}

	// ListenAndServe returns as soon as Shutdown starts; wait until Stop has
	// drained in-flight requests, otherwise main would exit and cut them off.
	<-a.stopped
	a.log.Info("HTTP server stopped")

	a.log.Info("Application stopped")
	return nil
}

// Stop gracefully terminates configured components. It is safe to call
// concurrently with Run, before Run, and more than once.
func (a *Application) Stop() {
	a.stopOnce.Do(func() {
		a.log.Info("Stopping HTTP server")
		a.httpServer.Shutdown()
		close(a.stopped)
	})
}
