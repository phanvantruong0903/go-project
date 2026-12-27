package repo

import (
	"context"
	"go_project/internal/entity"
)

type (
	UserRepo interface {
		Store(ctx context.Context, user *entity.User) error
		GetByID(ctx context.Context, id string) (entity.User, error)
		GetByEmail(ctx context.Context, email string) (entity.User, error)
	}
	SessionRepo interface {
		Create(ctx context.Context, session *entity.Session) error
		GetByToken(ctx context.Context, token string) error
		DeleteByToken(ctx context.Context, token string) error
		DeleteByUserID(ctx context.Context, userID string) error
	}
)
