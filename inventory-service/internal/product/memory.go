package product

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"sort"
	"sync"
	"time"
)

// MemoryStore is an in-memory Store used by tests and the -memory flag.
type MemoryStore struct {
	mu    sync.Mutex
	items map[string]Product
	now   func() time.Time
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{items: map[string]Product{}, now: time.Now}
}

func newID() string {
	b := make([]byte, 12)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func (s *MemoryStore) List(_ context.Context) ([]Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Product, 0, len(s.items))
	for _, p := range s.items {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].SKU < out[j].SKU })
	return out, nil
}

func (s *MemoryStore) Get(_ context.Context, id string) (Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.items[id]
	if !ok {
		return Product{}, ErrNotFound
	}
	return p, nil
}

func (s *MemoryStore) skuTaken(sku, exceptID string) bool {
	for id, p := range s.items {
		if p.SKU == sku && id != exceptID {
			return true
		}
	}
	return false
}

func (s *MemoryStore) Create(_ context.Context, p Product) (Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.skuTaken(p.SKU, "") {
		return Product{}, ErrDuplicateSKU
	}
	p.ID = newID()
	p.UpdatedAt = s.now().UTC()
	s.items[p.ID] = p
	return p, nil
}

func (s *MemoryStore) Update(_ context.Context, p Product) (Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[p.ID]; !ok {
		return Product{}, ErrNotFound
	}
	if s.skuTaken(p.SKU, p.ID) {
		return Product{}, ErrDuplicateSKU
	}
	p.UpdatedAt = s.now().UTC()
	s.items[p.ID] = p
	return p, nil
}

func (s *MemoryStore) Delete(_ context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}

func (s *MemoryStore) adjust(id string, delta int64) (Product, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.items[id]
	if !ok {
		return Product{}, ErrNotFound
	}
	if p.Stock+delta < 0 {
		return Product{}, ErrInsufficientStock
	}
	p.Stock += delta
	p.UpdatedAt = s.now().UTC()
	s.items[id] = p
	return p, nil
}

func (s *MemoryStore) Reserve(_ context.Context, id string, qty int64) (Product, error) {
	return s.adjust(id, -qty)
}

func (s *MemoryStore) Release(_ context.Context, id string, qty int64) (Product, error) {
	return s.adjust(id, qty)
}

func (s *MemoryStore) Ping(context.Context) error { return nil }
