package v1

import (
	"errors"
	"fmt"
	"go_project/internal/controller/restapi/v1/request"
	"go_project/internal/controller/restapi/v1/response"
	"go_project/internal/entity"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func getRequestID(ctx *gin.Context) string {
	if id, ok := ctx.Get("request_id"); ok {
		if s, ok := id.(string); ok {
			return s
		}
	}
	return fmt.Sprintf("req_%d", time.Now().UnixNano())
}

func (r *V1) register(ctx *gin.Context) {
	var body request.Register

	if err := ctx.Bind(&body); err != nil {
		r.l.Error(err, "rest api - v1 - register")

		ctx.JSON(http.StatusBadRequest, response.ErrorResponse{
			Success: false,
			Error: response.ErrorDetail{
				Code:      "VALIDATION_ERROR",
				Message:   "Invalid input data",
				RequestID: getRequestID(ctx),
				Timestamp: time.Now().UTC().Format(time.RFC3339),
			},
		})
		return
	}

	if err := r.v.Struct(body); err != nil {
		r.l.Error(err, "restapi - v1 - register")

		if errs, ok := err.(validator.ValidationErrors); ok {
			details := make([]response.FieldError, 0, len(errs))
			for _, e := range errs {
				details = append(details, response.FieldError{
					Field:   e.Field(),
					Tag:     e.Tag(),
					Message: e.Error(),
				})
			}
			ctx.JSON(http.StatusBadRequest, response.ErrorResponse{
				Success: false,
				Error: response.ErrorDetail{
					Code:      "VALIDATION_ERROR",
					Message:   "Invalid input data",
					RequestID: getRequestID(ctx),
					Timestamp: time.Now().UTC().Format(time.RFC3339),
					Details:   details,
				},
			})
			return
		}

		ctx.JSON(http.StatusBadRequest, response.ErrorResponse{
			Success: false,
			Error: response.ErrorDetail{
				Code:      "VALIDATION_ERROR",
				Message:   "Invalid input data",
				RequestID: getRequestID(ctx),
				Timestamp: time.Now().UTC().Format(time.RFC3339),
			},
		})
		return
	}

	user, err := r.u.Register(ctx, body.Username, body.Email, body.Password)
	if err != nil {
		r.l.Error("restapi - v1 - register")

		if errors.Is(err, entity.ErrUserAlreadyExists) {
			errorResponse(ctx, http.StatusConflict, "user already exists")
			return
		}

		errorResponse(ctx, http.StatusInternalServerError, "internal server error")
		return
	}

	ctx.JSON(http.StatusCreated, user)
}

func (r *V1) Login(ctx *gin.Context) {
	var body request.Login

	if err := ctx.Bind(&body); err != nil {
		r.l.Error(err, "rest api - v1 - register")
	}
}
