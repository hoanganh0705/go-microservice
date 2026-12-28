// Command gateway is Pulse's only public door: it speaks REST to the world,
// and ConnectRPC to the services behind it.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/hoanganh0705/go-microservice/gen/pulse/identity/v1/identityv1connect"
	"github.com/hoanganh0705/go-microservice/internal/gateway"
	"github.com/hoanganh0705/go-microservice/internal/platform/authn"
	"github.com/hoanganh0705/go-microservice/internal/platform/config"
	"github.com/hoanganh0705/go-microservice/internal/platform/logs"
	"github.com/hoanganh0705/go-microservice/internal/platform/rpc"
	"github.com/hoanganh0705/go-microservice/internal/platform/server"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gateway:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load("gateway", ":8080", os.Getenv, config.Identity, config.Signing)
	if err != nil {
		return err
	}
	log := logs.New(os.Stdout, cfg.Service, cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Create the RPC clients for the services we talk to but don't make RPC calls yet.
	orgs := rpc.NewClient(identityv1connect.NewOrganizationServiceClient, cfg.IdentityURL, log)
	members := rpc.NewClient(identityv1connect.NewMemberServiceClient, cfg.IdentityURL, log)

	// On a laptop the gateway makes itself a new key at every start. In prod it's a secret
	key := authn.NewKey()
	if cfg.SigningKey != "" {
		if key, err = authn.ParseKey(cfg.SigningKey); err != nil {
			return err
		}
	}
	tokens := authn.NewSigner(key)

	srv := server.New(log)
	srv.Handle("GET "+authn.JWKSPath, tokens.Keys())
	srv.Handle("/v1/", gateway.New(log, tokens, orgs, members).Handler())
	return srv.Run(ctx, cfg.HTTPAddr, cfg.ShutdownTimeout)
}
