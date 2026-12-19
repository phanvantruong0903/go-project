package v1

import (
	"go_project/internal/controller/restapi/v1/response"

	"github.com/gin-gonic/gin"
)

func ErrorMessage(ctx *gin.Context, code int, msg string) {
	ctx.AbortWithStatusJSON(code, response.Error{Error: msg})
}
