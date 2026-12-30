<<<<<<< HEAD
// Package identity is Pulse's identity service: organizations today, users and roles soon.
=======
>>>>>>> origin/main
package identity

import (
	"context"
	"errors"
	"sync"
	"time"
<<<<<<< HEAD
	"uuid"
)

// An Organization is a tenant: one customer account, and the owner of everything in it.
type Organization struct {
	ID        uuid.UUID
	Name      string
	Slug      string
	CreatedAt time.Time
}

// What a Store can say went wrong.
var (
	ErrNotFound  = errors.New("organization not found")
	ErrSlugTaken = errors.New("slug is already taken")
)

// A Store keeps organizations. The handler doesn't know where.
=======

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
>>>>>>> origin/main
type Store interface {
	Create(ctx context.Context, org Organization) error
	Get(ctx context.Context, id uuid.UUID) (Organization, error)
}

<<<<<<< HEAD
// MemoryStore is a Store in two maps, behind a mutex. A restart forgets everything.
type MemoryStore struct {
	mu    sync.Mutex
	orgs  map[uuid.UUID]Organization
	slugs map[string]bool
}

// NewMemoryStore returns an empty store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{orgs: map[uuid.UUID]Organization{}, slugs: map[string]bool{}}
}

// Create adds org, or returns ErrSlugTaken.
=======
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
>>>>>>> origin/main
func (s *MemoryStore) Create(ctx context.Context, org Organization) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.slugs[org.Slug] {
<<<<<<< HEAD
		return ErrSlugTaken
=======
		return ErrSlugTaken 
>>>>>>> origin/main
	}
	s.orgs[org.ID], s.slugs[org.Slug] = org, true
	return nil
}

<<<<<<< HEAD
// Get returns the organization with this ID, or ErrNotFound.
func (s *MemoryStore) Get(ctx context.Context, id uuid.UUID) (Organization, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	org, ok := s.orgs[id]
	if !ok {
		return Organization{}, ErrNotFound
	}
	return org, nil
=======
func (s *MemoryStore) Get(ctx context.Context, id uuid.UUID) (Organization, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	org, ok := s.orgs[id]
	
	if !ok {
		return Organization{}, ErrNotFound
	}

	return org, nil	
>>>>>>> origin/main
}
