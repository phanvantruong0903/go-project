package user

import (
	"context"
	"errors"
	"fmt"
	"go_project/internal/entity"
	"go_project/internal/repo"
	"go_project/internal/repo/persistent/user/sqlc"
	"go_project/pkg/postgres"

	"github.com/jackc/pgx/v5"
)

type Repo struct {
	pg      *postgres.Postgres
	queries *sqlc.Queries
}

var _ = (*Repo)(nil)

func New(pg *postgres.Postgres) repo.UserRepo {
	return newTraced(&Repo{
		pg:      pg,
		queries: sqlc.New(pg.Pool)})
}

func (r *Repo) Store(ctx context.Context, user *entity.User) error {
	_, err := r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		ID:           user.ID,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Username:     user.Username,
	})

	if err != nil {
		return fmt.Errorf("UserRepo - Store - r.queries: %w", err)
	}

	return nil
}

func (r *Repo) GetByID(ctx context.Context, id string) (entity.User, error) {
	user, err := r.queries.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.User{}, entity.ErrUserNotFound
		}
		return entity.User{}, fmt.Errorf("UserRepo - GetByID - r.queries.GetByID: %w", err)
	}

	return toEntity(user), nil
}

func (r *Repo) GetByEmail(ctx context.Context, email string) (entity.User, error) {
	user, err := r.queries.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return entity.User{}, entity.ErrUserNotFound
		}

		return entity.User{}, fmt.Errorf("UserRepo - GetByEmail - r.queries.GetByEmail: %w", err)
	}

	return toEntity(user), nil
}

func toEntity(user sqlc.User) entity.User {
	return entity.User{
		ID:           user.ID,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		Username:     user.Username,
		CreatedAt:    user.CreatedAt.Time,
		UpdatedAt:    user.UpdatedAt.Time,
	}
}
