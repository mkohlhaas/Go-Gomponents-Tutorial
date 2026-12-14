package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// ErrNotFound is returned by the store when a hat does not exist. Handlers
// translate it into a 404 page.
var ErrNotFound = errors.New("hat not found")

type Hat struct {
	ID          string
	Name        string
	Description string
	PriceCents  int
	InStock     bool
}

// Store is the seam between the web layer and the data. Today it is in
// memory; tomorrow it could be SQLite. The handlers do not care.
type Store interface {
	List(ctx context.Context) ([]Hat, error)
	Get(ctx context.Context, id string) (Hat, error)
	Create(ctx context.Context, h Hat) (Hat, error)
}

type MemoryStore struct {
	mu   sync.Mutex
	hats []Hat
	next int
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{hats: []Hat{
		{
			ID:          "party",
			Name:        "Party Hat",
			Description: "A striped cone hat for birthdays, launches, and other excuses.",
			PriceCents:  1900,
			InStock:     true,
		},
		{
			ID:          "wizard",
			Name:        "Wizard Hat",
			Description: "Tall, pointy, and excellent for dramatic entrances.",
			PriceCents:  4200,
			InStock:     false,
		},
		{
			ID:          "sun",
			Name:        "Sun Hat",
			Description: "Wide brim, light straw. Keeps the sun off your face.",
			PriceCents:  2500,
			InStock:     true,
		},
	}}
}

func (s *MemoryStore) List(ctx context.Context) ([]Hat, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Return a copy so callers cannot mutate the store's slice.
	hats := make([]Hat, len(s.hats))
	copy(hats, s.hats)
	return hats, nil
}

func (s *MemoryStore) Get(ctx context.Context, id string) (Hat, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, h := range s.hats {
		if h.ID == id {
			return h, nil
		}
	}
	return Hat{}, ErrNotFound
}

func (s *MemoryStore) Create(ctx context.Context, h Hat) (Hat, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.next++
	h.ID = fmt.Sprintf("hat-%d", s.next)
	s.hats = append(s.hats, h)
	return h, nil
}
