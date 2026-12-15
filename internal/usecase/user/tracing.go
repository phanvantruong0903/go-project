package user

import (
	"context"
	"go_project/internal/entity"
	"go_project/internal/usecase"
)

type tracedUseCase struct {
	userUseCase usecase.User
}

func newTraced(u usecase.User) usecase.User {
	return &tracedUseCase{userUseCase: u}
}

func (t tracedUseCase) Register(ctx context.Context, username, email, password string) (entity.User, error) {
	//TODO implement me
	panic("implement me")
}

func (t tracedUseCase) Login(ctx context.Context, email, password string) (string, error) {
	//TODO implement me
	panic("implement me")
}

func (t tracedUseCase) GetUser(ctx context.Context, userId string) (entity.User, error) {
	//TODO implement me
	panic("implement me")
}
