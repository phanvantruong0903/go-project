package v1

import (
	"go_project/internal/controller/restapi/v1/response"

	"github.com/gin-gonic/gin"
)

func errorResponse(ctx *gin.Context, code int, msg string) {
	ctx.AbortWithStatusJSON(code, response.Error{Error: msg})
}
