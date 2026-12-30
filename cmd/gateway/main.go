// Command gateway is Pulse's only public door: it speaks REST to the world,
// and ConnectRPC to the services behind it.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

<<<<<<< HEAD
	"github.com/dev-marker/pulse/gen/pulse/identity/v1/identityv1connect"
	"github.com/dev-marker/pulse/internal/gateway"
	"github.com/dev-marker/pulse/internal/platform/authn"
	"github.com/dev-marker/pulse/internal/platform/config"
	"github.com/dev-marker/pulse/internal/platform/logs"
	"github.com/dev-marker/pulse/internal/platform/rpc"
	"github.com/dev-marker/pulse/internal/platform/server"
=======
	"github.com/hoanganh0705/go-microservice/gen/pulse/identity/v1/identityv1connect"
	"github.com/hoanganh0705/go-microservice/internal/gateway"
	"github.com/hoanganh0705/go-microservice/internal/platform/authn"
	"github.com/hoanganh0705/go-microservice/internal/platform/config"
	"github.com/hoanganh0705/go-microservice/internal/platform/logs"
	"github.com/hoanganh0705/go-microservice/internal/platform/rpc"
	"github.com/hoanganh0705/go-microservice/internal/platform/server"
>>>>>>> origin/main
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

	auth := rpc.NewClient(identityv1connect.NewAuthServiceClient, cfg.IdentityURL, log)
	members := rpc.NewClient(identityv1connect.NewMemberServiceClient, cfg.IdentityURL, log)
	roles := rpc.NewClient(identityv1connect.NewRoleServiceClient, cfg.IdentityURL, log)
<<<<<<< HEAD
	sso := rpc.NewClient(identityv1connect.NewSSOServiceClient, cfg.IdentityURL, log)
=======
>>>>>>> origin/main

	// On a laptop the gateway makes itself a new key at every start. In prod it's a secret.
	key := authn.NewKey()
	if cfg.SigningKey != "" {
		if key, err = authn.ParseKey(cfg.SigningKey); err != nil {
			return err
		}
	}
	tokens := authn.NewSigner(key)

	srv := server.New(log)
	srv.Handle("GET "+authn.JWKSPath, tokens.Keys())
<<<<<<< HEAD
	srv.Handle("/v1/", gateway.New(log, tokens, auth, members, roles, sso, cfg.Env == "prod").Handler())
=======
	srv.Handle("/v1/", gateway.New(log, tokens, auth, members, roles, cfg.Env == "prod").Handler())
>>>>>>> origin/main
	return srv.Run(ctx, cfg.HTTPAddr, cfg.ShutdownTimeout)
}
