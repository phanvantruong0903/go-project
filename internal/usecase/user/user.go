package user

import (
	"context"
	"fmt"
	"go_project/internal/entity"
	"go_project/internal/repo"
	"go_project/internal/usecase"
	"time"
	"uuid"
)

type UseCase struct {
	userRepo repo.UserRepo
}

func New(r repo.UserRepo) usecase.User {
	return newTraced(&UseCase{r})
}

func (uc *UseCase) Register(ctx context.Context, username, email, password string) (entity.User, error) {
	now := time.Now().UTC()

	user := entity.User{
		ID:           uuid.New().String(),
		Username:     username,
		Email:        email,
		PasswordHash: password,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	err := uc.userRepo.Store(ctx, &user)
	if err != nil {
		return entity.User{}, fmt.Errorf("UserUseCase - Register - uc.repo.Store: %w", err)
	}

	return user, nil
}

func (uc *UseCase) Login(ctx context.Context, email, password string) (string, error) {
	//TODO implement me
	panic("implement me")
}

func (uc *UseCase) GetUser(ctx context.Context, userId string) (entity.User, error) {
	//TODO implement me
	panic("implement me")
}
