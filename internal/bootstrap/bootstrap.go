package bootstrap

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tablelink/config"
	"tablelink/internal/adapter/rest"
	"tablelink/internal/pkg/validator"

	"github.com/runsystemid/golog"
	"github.com/runsystemid/gontainer"
)

var appContainer = gontainer.New()

func Run(conf *config.Config) {
	// Set timezone to UTC
	loc, err := time.LoadLocation("UTC")
	if err != nil {
		panic(err)
	}
	time.Local = loc
	appContainer.RegisterService("config", conf)

	// Initialize struct validator
	appContainer.RegisterService("validator", validator.NewGoValidator())

	bootstrapContext, cancel := context.WithCancel(context.Background())
	golog.Info(bootstrapContext, "Serving...")

	// Register adapter
	RegisterRepository(conf.Database.AutoMigrate)
	RegisterRest()

	// Register application
	RegisterService()
	RegisterApi()

	// Startup the container
	if err := appContainer.Ready(); err != nil {
		golog.Panic(bootstrapContext, "Failed to populate service", err)
	}

	// Start server
	fiberApp := appContainer.GetServiceOrNil("fiber").(*rest.Fiber)
	errs := make(chan error, 2)
	go func() {
		golog.Info(bootstrapContext, fmt.Sprintf("Listening on port :%d", conf.Http.Port))
		errs <- fiberApp.Listen(fmt.Sprintf(":%d", conf.Http.Port))
	}()

	golog.Info(bootstrapContext, "Your app started")
	printLogo(conf.Http.Port)

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-quit
		golog.Info(bootstrapContext, "Signal termination received")
		cancel()
	}()

	<-bootstrapContext.Done()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	golog.Info(shutdownCtx, "Cleaning up resources...")

	appContainer.Shutdown()

	golog.Info(shutdownCtx, "Bye")
}

func RunMigrate(conf *config.Config) {
	appContainer.RegisterService("config", conf)

	bootstrapContext := context.Background()
	golog.Info(bootstrapContext, "Running database migrate...")

	// Register Repo
	RegisterMigrationOnly()

	// Startup the container
	if err := appContainer.Ready(); err != nil {
		golog.Panic(bootstrapContext, "Failed to populate service", err)
	}

	golog.Info(bootstrapContext, "Database migrated")

	// Shutdown the container
	appContainer.Shutdown()
}

func printLogo(port int) {
	fmt.Printf(`

TableLink

Running on port %d
`+"\n", port)
}
