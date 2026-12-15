package usecase

import (
	"context"
	"go_project/internal/entity"
)

type (
	User interface {
		Register(ctx context.Context, username, email, password string) (entity.User, error)
		Login(ctx context.Context, email, password string) (string, error)
		GetUser(ctx context.Context, userId string) (entity.User, error)
	}
)
