package session

import (
	"context"
	"go_project/internal/entity"
	"go_project/internal/repo"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const _tracerName = "truong_session_usecase"

type tracedRepo struct {
	sessionRepo repo.SessionRepo
}

func newTraced(sessionRepo repo.SessionRepo) repo.SessionRepo {
	return &tracedRepo{sessionRepo: sessionRepo}
}

func startSpan(ctx context.Context, name string, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	return otel.Tracer(_tracerName).Start(ctx, name, trace.WithAttributes(attrs...))
}

func endSpan(span trace.Span, err error) {
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}

	span.End()
}

func (t *tracedRepo) Create(ctx context.Context, s *entity.Session) error {
	ctx, span := startSpan(ctx, "SessionRepo.Create", attribute.String("session.id", s.ID))

	err := t.sessionRepo.Create(ctx, s)
	endSpan(span, err)

	return err
}

func (t *tracedRepo) GetByToken(ctx context.Context, token string) error {
	//TODO implement me
	panic("implement me")
}

func (t *tracedRepo) DeleteByToken(ctx context.Context, token string) error {
	//TODO implement me
	panic("implement me")
}

func (t *tracedRepo) DeleteByUserID(ctx context.Context, userID string) error {
	//TODO implement me
	panic("implement me")
}
