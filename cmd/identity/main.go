package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/hoanganh0705/go-microservice/gen/pulse/identity/v1/identityv1connect"
	"github.com/hoanganh0705/go-microservice/internal/identity"
	"github.com/hoanganh0705/go-microservice/internal/platform/config"
	"github.com/hoanganh0705/go-microservice/internal/platform/logs"
	"github.com/hoanganh0705/go-microservice/internal/platform/postgres"
	"github.com/hoanganh0705/go-microservice/internal/platform/rpc"
	"github.com/hoanganh0705/go-microservice/internal/platform/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "identity:", err) // write the error to stderr, so it shows up in the container's terminal, and in the pod's logs when running in Kubernetes
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load("identity", ":8081", os.Getenv, config.Database)
	if err != nil {
		return err
	}
	log := logs.New(os.Stdout, cfg.Service, cfg.LogLevel)

	// the context is used to signal the server and the database connection pool to shut down gracefully when the process receives an interrupt signal (Ctrl+C) or a termination signal (SIGTERM)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := postgres.Open(ctx, cfg.DatabaseURL, cfg.Service)
	if err != nil {
		return err
	}
	defer db.Close()

	srv := server.New(log)
	srv.AddCheck("postgres", db.Ping)
	store := identity.NewPostgresStore(db)
	orgs := identity.NewHandler(store)
	srv.Handle(identityv1connect.NewOrganizationServiceHandler(orgs, rpc.HandlerOptions(log)))
	members := identity.NewMemberHandler(store)
	srv.Handle(identityv1connect.NewMemberServiceHandler(members, rpc.HandlerOptions(log)))
	return srv.Run(ctx, cfg.HTTPAddr, cfg.ShutdownTimeout)
}
