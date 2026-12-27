package v1

import (
	"go_project/internal/usecase"
	"go_project/pkg/logger"
	"go_project/pkg/validator"

	"github.com/gin-gonic/gin"
)

func NewRouter(apiV1Group *gin.RouterGroup, u usecase.User, l logger.Interface) {
	r := &V1{u: u, l: l, v: validator.Validate}

	authGroup := apiV1Group.Group("/auth")
	{
		authGroup.POST("/register", r.register)
		authGroup.POST("/login", r.Login)
	}
}
