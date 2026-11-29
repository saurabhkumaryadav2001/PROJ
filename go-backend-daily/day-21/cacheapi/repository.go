package main

import (
	"context"
	"sync"
)

type MemoryProductRepository struct {
	mu    sync.RWMutex
	items map[string]Product
}

func NewMemoryProductRepository() *MemoryProductRepository {
	return &MemoryProductRepository{items: map[string]Product{
		"1001": {ID: "1001", Name: "Mechanical Keyboard", Description: "Compact wired keyboard", Price: 2499},
		"1002": {ID: "1002", Name: "Wireless Mouse", Description: "Ergonomic wireless mouse", Price: 1299},
	}}
}

func (r *MemoryProductRepository) Get(ctx context.Context, id string) (Product, error) {
	if err := ctx.Err(); err != nil {
		return Product{}, err
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	product, ok := r.items[id]
	if !ok {
		return Product{}, ErrNotFound
	}
	return product, nil
}

func (r *MemoryProductRepository) Update(ctx context.Context, product Product) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[product.ID]; !ok {
		return ErrNotFound
	}
	r.items[product.ID] = product
	return nil
}

var _ ProductRepository = (*MemoryProductRepository)(nil)
var _ Cache = (*RedisClient)(nil)
