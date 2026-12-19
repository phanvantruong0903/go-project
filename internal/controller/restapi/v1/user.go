package v1

import (
	"go_project/internal/controller/restapi/v1/request"

	"github.com/gin-gonic/gin"
)

func (r *V1) register(ctx *gin.Context) {
	var body request.Register

	if err := ctx.Bind(&body); err != nil {
		r.l.Error(err, "rest api - v1 - register")
	}
}

func (r *V1) Login(ctx *gin.Context) {
	var body request.Login

	if err := ctx.Bind(&body); err != nil {
		r.l.Error(err, "rest api - v1 - register")
	}
}
