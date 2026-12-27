package app

import (
	"fmt"
	"go_project/config"
	"go_project/internal/controller/restapi"
	persistUserRepo "go_project/internal/repo/persistent/user"
	"go_project/internal/usecase"
	"go_project/internal/usecase/user"
	"go_project/pkg/httpserver"
	"go_project/pkg/logger"
	"go_project/pkg/postgres"
	"os"
	"os/signal"
	"syscall"
)

type (
	useCases struct {
		user usecase.User
	}
)

type servers struct {
	http *httpserver.Server
}

func initUseCases(pg *postgres.Postgres) useCases {
	userRepo := persistUserRepo.New(pg)
	return useCases{
		user: user.New(userRepo),
	}
}

func initServers(cfg *config.Config, uc useCases, l logger.Interface) servers {
	http := httpserver.New(httpserver.Port(cfg.HTTP.Port))
	restapi.NewRouter(http.App, cfg, uc.user, l)

	return servers{http}
}

func (s *servers) startServers() {
	s.http.Start()
}

func (s *servers) waitForShutdown(l logger.Interface) {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	var err error

	select {
	case sig := <-interrupt:
		l.Info("app - Run - signal: %s", sig.String())
	case err = <-s.http.Notify():
		l.Error(fmt.Errorf("app - Run - httpServer.Notify: %w", err))
	}

	s.shutdownServers(l)
}

func (s *servers) shutdownServers(l logger.Interface) {
	if err := s.http.Shutdown(); err != nil {
		l.Error(fmt.Errorf("app - Run - httpServer.Shutdown: %w", err))
	}
}

func Run(cfg *config.Config) {
	l := logger.New(cfg.Log.Level)

	pg, err := postgres.New(cfg.Pg.URL, postgres.MaxPoolSize(cfg.Pg.PoolMax))
	if err != nil {
		l.Fatal(fmt.Errorf("app - Run - postgres.New: %w", err))
	}
	defer pg.Close()

	uc := initUseCases(pg)
	s := initServers(cfg, uc, l)
	s.startServers()
	s.waitForShutdown(l)
}
