package middleware

import (
	"fmt"
	"go_project/pkg/logger"
	"runtime/debug"
	"strings"

	"github.com/gin-gonic/gin"
)

func buildPanicMessage(ctx *gin.Context, err any) string {
	var result strings.Builder

	result.WriteString(ctx.ClientIP())
	result.WriteString(" - ")
	result.WriteString(ctx.Request.Method)
	result.WriteString(" ")
	result.WriteString(ctx.Request.URL.RequestURI())
	result.WriteString(" PANIC DETECTED: ")
	fmt.Fprintf(&result, "%v\n%s\n", err, debug.Stack())

	return result.String()
}

func Recovery(l logger.Interface) gin.HandlerFunc {
	return gin.CustomRecovery(func(ctx *gin.Context, err any) {
		l.Error(buildPanicMessage(ctx, err))
	})
}
