package product_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/ChumelRamirez/stockroom/inventory-service/internal/product"
)

// These tests run against a real MongoDB when MONGO_TEST_URI is set
// (CI starts one as a service container). Locally:
//
//	MONGO_TEST_URI=mongodb://localhost:27017 go test ./...
func mongoStore(t *testing.T) *product.MongoStore {
	t.Helper()
	uri := os.Getenv("MONGO_TEST_URI")
	if uri == "" {
		t.Skip("MONGO_TEST_URI not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	db := fmt.Sprintf("stockroom_test_%d", time.Now().UnixNano()) // dots are not allowed in db names
	t.Cleanup(func() {
		_ = client.Database(db).Drop(context.Background())
		_ = client.Disconnect(context.Background())
	})
	s, err := product.NewMongoStore(ctx, client, db)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestMongoDuplicateSKU(t *testing.T) {
	s := mongoStore(t)
	ctx := context.Background()
	if _, err := s.Create(ctx, product.Product{SKU: "A", Name: "a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(ctx, product.Product{SKU: "A", Name: "b"}); !errors.Is(err, product.ErrDuplicateSKU) {
		t.Fatalf("got %v, want ErrDuplicateSKU", err)
	}
}

func TestMongoReserve(t *testing.T) {
	s := mongoStore(t)
	ctx := context.Background()
	p, _ := s.Create(ctx, product.Product{SKU: "B", Name: "b", Stock: 10})

	var wg sync.WaitGroup
	var ok atomic.Int32
	for range 30 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := s.Reserve(ctx, p.ID, 1); err == nil {
				ok.Add(1)
			}
		}()
	}
	wg.Wait()
	if ok.Load() != 10 {
		t.Fatalf("%d reservations succeeded, want 10", ok.Load())
	}
	if _, err := s.Reserve(ctx, p.ID, 1); !errors.Is(err, product.ErrInsufficientStock) {
		t.Fatalf("got %v, want ErrInsufficientStock", err)
	}
	if _, err := s.Reserve(ctx, "missing", 1); !errors.Is(err, product.ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}
