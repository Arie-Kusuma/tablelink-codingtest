package application

import (
	"tablelink/internal/adapter/rest"
	"tablelink/internal/application/api"
	"tablelink/internal/pkg/custommiddleware"
)

type Api struct {
	App                *rest.Fiber                            `inject:"fiber"`
	AuthMiddleware     custommiddleware.AuthMiddlewareService `inject:"authMiddleware"`
	HealthCheckHandler api.HealthCheckAPI                     `inject:"healthCheckHandler"`
	UserHandler        api.UserAPI                            `inject:"userHandler"`
	AuthHandler        api.AuthAPI                            `inject:"authHandler"`
}

func (a *Api) Startup() error {
	a.App.Get("/ping", a.HealthCheckHandler.Ping)
	a.App.Get("/ready", a.HealthCheckHandler.Ready)
	a.App.Get("/version", a.HealthCheckHandler.Version)

	v1 := a.App.Group("/v1")
	api.AuthRoutes(v1, a.AuthMiddleware, a.AuthHandler)
	api.UserRoutes(v1, a.AuthMiddleware, a.UserHandler)

	return nil
}

func (a *Api) Shutdown() error {
	return nil
}
