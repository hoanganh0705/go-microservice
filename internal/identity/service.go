package identity

import (
	"connectrpc.com/connect"
<<<<<<< HEAD

	"github.com/dev-marker/pulse/gen/pulse/identity/v1/identityv1connect"
	"github.com/dev-marker/pulse/internal/platform/server"
=======
	"github.com/hoanganh0705/go-microservice/gen/pulse/identity/v1/identityv1connect"
	"github.com/hoanganh0705/go-microservice/internal/platform/server"
>>>>>>> origin/main
)

// Mount serves identity's whole contract on srv. Every service in it goes behind
// opts, so the test next to this file can prove that none of them was forgotten.
func Mount(
	srv *server.Server, orgs Store, members *MemberHandler, roles *RoleHandler, auth *AuthHandler,
<<<<<<< HEAD
	sso *SSOHandler, opts connect.HandlerOption,
=======
	opts connect.HandlerOption,
>>>>>>> origin/main
) {
	srv.Handle(identityv1connect.NewOrganizationServiceHandler(NewHandler(orgs), opts))
	srv.Handle(identityv1connect.NewMemberServiceHandler(members, opts))
	srv.Handle(identityv1connect.NewRoleServiceHandler(roles, opts))
	srv.Handle(identityv1connect.NewAuthServiceHandler(auth, opts))
<<<<<<< HEAD
	srv.Handle(identityv1connect.NewSSOServiceHandler(sso, opts))
}
=======
}
>>>>>>> origin/main
