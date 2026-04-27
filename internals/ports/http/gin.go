package http

import (
	"fmt"
	"github.com/Pr3c10us/impact/internals/adapters"
	"github.com/Pr3c10us/impact/internals/ports/http/impact"
	"github.com/Pr3c10us/impact/internals/services"
	"github.com/Pr3c10us/impact/packages/configs"
	"github.com/Pr3c10us/impact/packages/middlewares"
	"github.com/Pr3c10us/impact/packages/response"
	"github.com/gin-gonic/gin"
)

type GinServer struct {
	Services    *services.Services
	Adapters    *adapters.Adapters
	Engine      *gin.Engine
	Environment *configs.EnvironmentVariables
}

func NewGinServer(services *services.Services, adapters *adapters.Adapters, environment *configs.EnvironmentVariables) *GinServer {
	ginServer := &GinServer{
		Services:    services,
		Adapters:    adapters,
		Engine:      gin.Default(),
		Environment: environment,
	}

	// Set up CORS
	ginServer.Engine.Use(middlewares.CORSMiddleware(environment.AllowedOrigins))

	// Middlewares
	ginServer.Engine.Use(middlewares.ErrorHandlerMiddleware())
	ginServer.Engine.NoRoute(middlewares.RouteNotFoundMiddleware())

	ginServer.health()
	ginServer.impactRoutes()

	return ginServer
}

func (server *GinServer) health() {
	server.Engine.GET("/health", func(c *gin.Context) {
		response.NewSuccessResponse("server up!!!", nil, nil).Send(c)
	})
}
func (server *GinServer) impactRoutes() {
	handler := impact.NewImpactHandler(server.Services.ImpactServices, server.Environment)
	impactRoute := server.Engine.Group("/api/v1/impact")
	{
		impactRoute.POST("", handler.AddImpact)
	}
}

func (server *GinServer) Run() {
	err := server.Engine.Run(server.Environment.Port)
	if err != nil {
		fmt.Println("panic", "failed to start server")
	}
}
