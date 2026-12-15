package user

import (
	"context"
	"go_project/internal/entity"
	"go_project/internal/repo"
	"go_project/pkg/postgres"
)

type Repo struct {
	pg *postgres.Postgres
}

func New(pg *postgres.Postgres) repo.UserRepo {
	return newTraced(&Repo{pg})
}

func (r *Repo) Store(ctx context.Context, user *entity.User) error {
	//TODO implement me
	panic("implement me")
}

func (r *Repo) GetByID(ctx context.Context, id string) (entity.User, error) {
	//TODO implement me
	panic("implement me")
}

func (r *Repo) GetByEmail(ctx context.Context, email string) (entity.User, error) {
	//TODO implement me
	panic("implement me")
}
