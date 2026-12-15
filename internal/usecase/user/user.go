package user

import (
	"context"
	"go_project/internal/entity"
	"go_project/internal/repo"
	"go_project/internal/usecase"
)

type UseCase struct {
	userRepo repo.UserRepo
}

func New(r repo.UserRepo) usecase.User {
	return newTraced(&UseCase{r})
}

func (u UseCase) Register(ctx context.Context, username, email, password string) (entity.User, error) {
	//TODO implement me
	panic("implement me")
}

func (u UseCase) Login(ctx context.Context, email, password string) (string, error) {
	//TODO implement me
	panic("implement me")
}

func (u UseCase) GetUser(ctx context.Context, userId string) (entity.User, error) {
	//TODO implement me
	panic("implement me")
}
