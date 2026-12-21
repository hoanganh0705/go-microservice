package identity

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"connectrpc.com/connect"
	identityv1 "github.com/hoanganh0705/go-microservice/gen/pulse/identity/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// handler serves OrganizationService, the contract in organizations.proto
type Handler struct {
	store Store
}

// NewHandler returns a Handler that keeps it organizations in store
func NewHandler(store Store) *Handler {
	return &Handler{store: store}
}

// A slug goes in URL: lowercase letters, digits, in group joined by dash
var slugRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Create Organization check the name and the slug, and stores a new organization.
func (h *Handler) CreateOrganization(ctx context.Context, req *identityv1.CreateOrganizationRequest) (*identityv1.CreateOrganizationResponse, error) {
	name := strings.TrimSpace(req.GetName())	
	if n := utf8.RuneCountInString(name); n < 1 || n > 100 {
		return nil, invalid("name must be between 1 and 100 characters")
	}
	slug := req.GetSlug()
	if len(slug) < 3 || len(slug) > 40 || !slugRE.MatchString(slug) {
		return nil, invalid("slug must be between 3 and 40 characters, lowercase letters, digits, in group joined by dash")
	}

	org := Organization{ID: uuid.NewV7(), Name: name, Slug: slug, CreatedAt: time.Now().UTC()}
	if err := h.store.Create(ctx, org); err != nil {
		return nil, coded(err)
	}
	return &identityv1.CreateOrganizationResponse{Organization: toProto(org)}, nil	
}

// GetOrganization returns one organization by its ID.
func (h *Handler) GetOrganization(ctx context.Context, req *identityv1.GetOrganizationRequest) (*identityv1.GetOrganizationResponse, error) {
	id, err := uuid.Parse(req.GetId())
	if err != nil {
		return nil, invalid("id must be a UUID")
	}

	org, err := h.store.Get(ctx, id)
	if err != nil {
		return nil, coded(err)
	}
	return &identityv1.GetOrganizationResponse{Organization: toProto(org)}, nil
}

func invalid(msg string) error {
	return connect.NewError(connect.CodeInvalidArgument, errors.New(msg))
}

// coded gives an error from the store the code the caller can act on
func coded(err error) error {
	switch {
	case errors.Is(err, ErrNotFound):
		return connect.NewError(connect.CodeNotFound, err)
	case errors.Is(err, ErrSlugTaken):
		return connect.NewError(connect.CodeAlreadyExists, err)
	}
	return err
}

func toProto(o Organization) *identityv1.Organization {
	return &identityv1.Organization{
		Id:		o.ID.String(),
		Name:	o.Name,
		Slug:	o.Slug,
		CreatedAt: timestamppb.New(o.CreatedAt),
	}
}