package middleware

import (
	"go_project/pkg/logger"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

func buildRequestMessage(ctx *gin.Context) string {
	var result strings.Builder

	result.WriteString(ctx.ClientIP())
	result.WriteString(" - ")
	result.WriteString(ctx.Request.Method)
	result.WriteString(" ")
	result.WriteString(ctx.Request.URL.RequestURI())
	result.WriteString(" - ")
	result.WriteString(strconv.Itoa(ctx.Writer.Status()))
	result.WriteString(" ")
	result.WriteString(strconv.Itoa(ctx.Writer.Size()))

	return result.String()
}

func Logger(l logger.Interface) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Next()

		l.Info("%s", buildRequestMessage(ctx))
	}
}
