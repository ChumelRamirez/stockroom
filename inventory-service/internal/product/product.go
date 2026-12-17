// Package product holds the inventory domain model and the storage contract.
package product

import (
	"context"
	"errors"
	"strings"
	"time"
)

// Product is an item kept in stock.
type Product struct {
	ID          string    `json:"id" bson:"_id"`
	SKU         string    `json:"sku" bson:"sku"`
	Name        string    `json:"name" bson:"name"`
	Description string    `json:"description,omitempty" bson:"description,omitempty"`
	PriceCents  int64     `json:"priceCents" bson:"priceCents"`
	Stock       int64     `json:"stock" bson:"stock"`
	UpdatedAt   time.Time `json:"updatedAt" bson:"updatedAt"`
}

var (
	ErrNotFound          = errors.New("product not found")
	ErrDuplicateSKU      = errors.New("a product with this SKU already exists")
	ErrInsufficientStock = errors.New("insufficient stock")
)

// ValidationError describes an invalid input field.
type ValidationError struct{ Field, Msg string }

func (e ValidationError) Error() string { return e.Field + ": " + e.Msg }

// Validate checks the fields a client can set.
func (p *Product) Validate() error {
	p.SKU = strings.TrimSpace(p.SKU)
	p.Name = strings.TrimSpace(p.Name)
	switch {
	case p.SKU == "":
		return ValidationError{"sku", "is required"}
	case len(p.SKU) > 32:
		return ValidationError{"sku", "must be at most 32 characters"}
	case p.Name == "":
		return ValidationError{"name", "is required"}
	case p.PriceCents < 0:
		return ValidationError{"priceCents", "must not be negative"}
	case p.Stock < 0:
		return ValidationError{"stock", "must not be negative"}
	}
	return nil
}

// Store persists products. Reserve and Release must be atomic so that two
// concurrent orders can never take the same unit of stock.
type Store interface {
	List(ctx context.Context) ([]Product, error)
	Get(ctx context.Context, id string) (Product, error)
	Create(ctx context.Context, p Product) (Product, error)
	Update(ctx context.Context, p Product) (Product, error)
	Delete(ctx context.Context, id string) error
	// Reserve takes qty units out of stock, or fails with ErrInsufficientStock.
	Reserve(ctx context.Context, id string, qty int64) (Product, error)
	// Release puts qty units back into stock (e.g. a cancelled order).
	Release(ctx context.Context, id string, qty int64) (Product, error)
	Ping(ctx context.Context) error
}
