package app

import (
	"go_project/config"
	persistUserRepo "go_project/internal/repo/persistent/user"
	"go_project/internal/usecase"
	"go_project/internal/usecase/user"
	"go_project/pkg/httpserver"
	"go_project/pkg/postgres"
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

func initServers(cfg *config.Config) servers {
	http := httpserver.New(httpserver.Port(cfg.HTTP.Port))
	return servers{http}
}

func (s *servers) startServers() {
	s.http.Start()
}

func (s *servers) shutdownServers() {
	s.http.Shutdown()
}
