package v1

import (
	"go_project/internal/usecase"
	"go_project/pkg/logger"

	"github.com/go-playground/validator/v10"
)

type V1 struct {
	u usecase.User
	l logger.Interface
	v *validator.Validate
}
