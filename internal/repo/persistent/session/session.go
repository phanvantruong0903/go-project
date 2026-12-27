package session

import (
	"context"
	"fmt"
	"go_project/internal/entity"
	"go_project/internal/repo"
	"go_project/pkg/postgres"
)

type Repo struct {
	pg *postgres.Postgres
}

var _ = (*Repo)(nil)

func New(pg *postgres.Postgres) repo.SessionRepo {
	return newTraced(&Repo{pg: pg})
}

func (r *Repo) Create(ctx context.Context, s *entity.Session) error {
	query := `INSERT INTO sessions (id, user_id, device_id, device_name, device_type, ip_address, user_agent, created_at, last_active_at, expires_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`
	_, err := r.pg.Pool.Exec(ctx, query, s.ID, s.UserID, s.DeviceID, s.DeviceName, s.DeviceType, s.IpAddress, s.UserAgent, s.CreatedAt, s.LastActiveAt, s.ExpiresAt)

	if err != nil {
		return fmt.Errorf("SessionRepo - Create - r.pg.Exec: %w", err)
	}

	return nil
}

func (r *Repo) GetByToken(ctx context.Context, token string) error {
	//TODO implement me
	panic("implement me")
}

func (r *Repo) DeleteByToken(ctx context.Context, token string) error {
	//TODO implement me
	panic("implement me")
}

func (r *Repo) DeleteByUserID(ctx context.Context, userID string) error {
	//TODO implement me
	panic("implement me")
}
