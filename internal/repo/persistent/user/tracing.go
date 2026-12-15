package user

import (
	"context"
	"go_project/internal/entity"
	"go_project/internal/repo"
)

type tracedRepo struct {
	userRepo repo.UserRepo
}

func newTraced(userRepo repo.UserRepo) repo.UserRepo {
	return &tracedRepo{userRepo: userRepo}
}

func (t tracedRepo) Store(ctx context.Context, user *entity.User) error {
	//TODO implement me
	panic("implement me")
}

func (t tracedRepo) GetByID(ctx context.Context, id string) (entity.User, error) {
	//TODO implement me
	panic("implement me")
}

func (t tracedRepo) GetByEmail(ctx context.Context, email string) (entity.User, error) {
	//TODO implement me
	panic("implement me")
}
