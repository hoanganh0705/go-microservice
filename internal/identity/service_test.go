package identity

import (
	"log/slog"
	"testing"

<<<<<<< HEAD
	"github.com/dev-marker/pulse/internal/platform/authn"
	"github.com/dev-marker/pulse/internal/platform/rpc"
	"github.com/dev-marker/pulse/internal/platform/rpc/rpctest"
	"github.com/dev-marker/pulse/internal/platform/server"
=======
	"github.com/hoanganh0705/go-microservice/internal/platform/authn"
	"github.com/hoanganh0705/go-microservice/internal/platform/rpc"
	"github.com/hoanganh0705/go-microservice/internal/platform/rpc/rpctest"
	"github.com/hoanganh0705/go-microservice/internal/platform/server"
>>>>>>> origin/main
)

// Every call identity offers must refuse a caller with no token. The stores are nil
// on purpose: a call that gets as far as a store has already gone too far.
func TestEveryCallNeedsAToken(t *testing.T) {
	log := slog.New(slog.DiscardHandler)
	srv := server.New(log)
<<<<<<< HEAD
	Mount(srv, nil, nil, nil, nil, nil, rpc.HandlerOptions(log, authn.NewVerifier(authn.Keys{})))
=======
	Mount(srv, nil, nil, nil, nil, rpc.HandlerOptions(log, authn.NewVerifier(authn.Keys{})))
>>>>>>> origin/main
	rpctest.RequireToken(t, srv, "pulse.identity.v1")
}

// Every call says who may make it, and every role gets what the contracts say:
// no more, and no less. This time the handlers are real, on the real database,
// because a call that's allowed runs.
func TestPermissionMatrix(t *testing.T) {
	auth, mail := newAuth(t)
	log := slog.New(slog.DiscardHandler)
	members := NewMemberHandler(auth.store, mail, log, "http://pulse.test")
	signer := authn.NewSigner(authn.NewKey())
	srv := server.New(log)
	opts := rpc.HandlerOptions(log, authn.NewVerifier(signer.Keys()))
<<<<<<< HEAD
	Mount(srv, auth.store, members, NewRoleHandler(auth.store), auth, NewSSOHandler(auth, true), opts)
=======
	Mount(srv, auth.store, members, NewRoleHandler(auth.store), auth, opts)
>>>>>>> origin/main
	rpctest.Matrix(t, srv, signer, "pulse.identity.v1")
}
