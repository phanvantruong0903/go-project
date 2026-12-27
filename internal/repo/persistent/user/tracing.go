package user

import (
	"context"
	"go_project/internal/entity"
	"go_project/internal/repo"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const _tracerName = "truong_user_usecase"

type tracedRepo struct {
	userRepo repo.UserRepo
}

func newTraced(userRepo repo.UserRepo) repo.UserRepo {
	return &tracedRepo{userRepo: userRepo}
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

func (t tracedRepo) Store(ctx context.Context, user *entity.User) error {
	ctx, span := startSpan(ctx, "UserRepo.Store", attribute.String("user.id", user.ID))

	err := t.userRepo.Store(ctx, user)
	endSpan(span, err)

	return err
}

func (t tracedRepo) GetByID(ctx context.Context, id string) (entity.User, error) {
	ctx, span := startSpan(ctx, "UserRepo.GetById", attribute.String("user.id", id))

	user, err := t.userRepo.GetByID(ctx, id)
	endSpan(span, err)

	return user, nil

}

func (t tracedRepo) GetByEmail(ctx context.Context, email string) (entity.User, error) {
	ctx, span := startSpan(ctx, "UserRepo.GetByEmail", attribute.String("user.email", email))

	user, err := t.userRepo.GetByEmail(ctx, email)
	endSpan(span, err)

	return user, nil
}
