package restapi

import (
	"go_project/config"
	"go_project/internal/controller/restapi/middleware"
	v1 "go_project/internal/controller/restapi/v1"
	"go_project/internal/usecase"
	"go_project/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.opentelemetry.io/contrib/instrumentation/github.com/gin-gonic/gin/otelgin"
)

func NewRouter(app *gin.Engine, cfg *config.Config, t usecase.User, l logger.Interface) {
	app.Use(middleware.Logger(l))
	app.Use(middleware.Recovery(l))

	// Prometheus
	if cfg.Metrics.Enabled {
		app.GET("/metrics", gin.WrapH(promhttp.Handler()))
	}

	// Swagger
	if cfg.Swagger.Enabled {
		app.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	}

	apiV1Group := app.Group("/v1")
	{
		if cfg.Tracing.Enabled {
			apiV1Group.Use(otelgin.Middleware(cfg.App.Name))
		}

		v1.NewRouter(apiV1Group, t, l)
	}
}
