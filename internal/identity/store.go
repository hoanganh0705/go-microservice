package identity

import (
	"context"
	"errors"
	"sync"
	"time"

	"uuid"
)

// An organization is a tenant: one customer account, the owner of everything in it
type Organization struct {
	ID		  uuid.UUID
	Name	  string
	Slug	  string
	CreatedAt time.Time
}

// What a Store can say went wrong
var (
	ErrNotFound = errors.New("organization not found")
	ErrSlugTaken = errors.New("slug already taken")
)

// A Store keeps organizations. The handler doesn't know where
type Store interface {
	Create(ctx context.Context, org Organization) error
	Get(ctx context.Context, id uuid.UUID) (Organization, error)
}

// memoryStore is a Store in 2 maps, behind a mutex. A restart forget everything
type MemoryStore struct {
	mu sync.Mutex
	orgs map[uuid.UUID]Organization
	slugs map[string]bool
}

// NewMemoryStore returns an empty store
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		orgs: map[uuid.UUID]Organization{},
		slugs: map[string]bool{},
	}
} 

// create adds org, or return ErrSlugTaken if the slug is already used
func (s *MemoryStore) Create(ctx context.Context, org Organization) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.slugs[org.Slug] {
		return ErrSlugTaken 
	}
	s.orgs[org.ID], s.slugs[org.Slug] = org, true
	return nil
}

func (s *MemoryStore) Get(ctx context.Context, id uuid.UUID) (Organization, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	org, ok := s.orgs[id]
	
	if !ok {
		return Organization{}, ErrNotFound
	}

	return org, nil	
}
