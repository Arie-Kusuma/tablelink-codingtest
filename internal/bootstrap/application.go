package bootstrap

import (
	"tablelink/internal/application"
	"tablelink/internal/application/api"
	"tablelink/internal/application/service"
	"tablelink/internal/pkg/custommiddleware"
)

func RegisterService() {
	appContainer.RegisterService("userService", new(service.User))
	appContainer.RegisterService("authService", new(service.Auth))

}

func RegisterApi() {
	appContainer.RegisterService("healthCheckHandler", new(api.HealthCheckHandler))
	appContainer.RegisterService("userHandler", new(api.UserHandler))
	appContainer.RegisterService("authHandler", new(api.AuthHandler))

	appContainer.RegisterService("authMiddleware", new(custommiddleware.AuthMiddleware))
	appContainer.RegisterService("api", new(application.Api))
}
