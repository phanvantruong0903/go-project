package user

import (
	"context"
	"go_project/internal/entity"
	"go_project/internal/usecase"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const _tracerName = "truong_user_usecase"

type tracedUseCase struct {
	userUseCase usecase.User
}

func newTraced(u usecase.User) usecase.User {
	return &tracedUseCase{userUseCase: u}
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

func (t *tracedUseCase) Register(ctx context.Context, username, email, password string) (entity.User, error) {
	ctx, span := startSpan(ctx, "UserUseCase.Register", attribute.String("user.email", email))

	result, err := t.userUseCase.Register(ctx, username, email, password)
	endSpan(span, err)

	return result, nil
}

func (t *tracedUseCase) Login(ctx context.Context, email, password string) (string, error) {
	ctx, span := startSpan(ctx, "UserUseCase.Login", attribute.String("user.email", email))

	result, err := t.userUseCase.Login(ctx, email, password)
	endSpan(span, err)

	return result, nil
}

func (t *tracedUseCase) GetUser(ctx context.Context, userId string) (entity.User, error) {
	ctx, span := startSpan(ctx, "UserUseCase.GetUser", attribute.String("user.id", userId))

	result, err := t.userUseCase.GetUser(ctx, userId)
	endSpan(span, err)

	return result, err
}
