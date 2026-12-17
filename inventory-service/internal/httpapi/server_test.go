package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/ChumelRamirez/stockroom/inventory-service/internal/httpapi"
	"github.com/ChumelRamirez/stockroom/inventory-service/internal/product"
)

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := httptest.NewServer(httpapi.New(product.NewMemoryStore(), log).Handler())
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, srv *httptest.Server, method, path string, body any) (*http.Response, []byte) {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, srv.URL+path, r)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	return resp, data
}

func create(t *testing.T, srv *httptest.Server, sku string, stock int64) product.Product {
	t.Helper()
	resp, data := do(t, srv, "POST", "/api/products",
		map[string]any{"sku": sku, "name": "Item " + sku, "priceCents": 1999, "stock": stock})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create: got %d %s", resp.StatusCode, data)
	}
	var p product.Product
	_ = json.Unmarshal(data, &p)
	return p
}

func TestCreateValidation(t *testing.T) {
	srv := newServer(t)
	tests := []struct {
		name string
		body any
		want int
	}{
		{"missing sku", map[string]any{"name": "x"}, http.StatusBadRequest},
		{"missing name", map[string]any{"sku": "A"}, http.StatusBadRequest},
		{"negative price", map[string]any{"sku": "A", "name": "x", "priceCents": -1}, http.StatusBadRequest},
		{"negative stock", map[string]any{"sku": "A", "name": "x", "stock": -1}, http.StatusBadRequest},
		{"unknown field", map[string]any{"sku": "A", "name": "x", "colour": "red"}, http.StatusBadRequest},
		{"valid", map[string]any{"sku": "A", "name": "x", "stock": 3}, http.StatusCreated},
		{"duplicate sku", map[string]any{"sku": "A", "name": "y"}, http.StatusConflict},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp, data := do(t, srv, "POST", "/api/products", tc.body)
			if resp.StatusCode != tc.want {
				t.Fatalf("got %d (%s), want %d", resp.StatusCode, data, tc.want)
			}
		})
	}
}

func TestCRUD(t *testing.T) {
	srv := newServer(t)
	p := create(t, srv, "KB-01", 5)

	if resp, _ := do(t, srv, "GET", "/api/products/"+p.ID, nil); resp.StatusCode != http.StatusOK {
		t.Fatalf("get: %d", resp.StatusCode)
	}
	p.Name = "Mechanical keyboard"
	resp, data := do(t, srv, "PUT", "/api/products/"+p.ID,
		map[string]any{"sku": p.SKU, "name": p.Name, "priceCents": 4999, "stock": 7})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("update: %d %s", resp.StatusCode, data)
	}
	var updated product.Product
	_ = json.Unmarshal(data, &updated)
	if updated.Name != "Mechanical keyboard" || updated.Stock != 7 {
		t.Fatalf("unexpected update result: %+v", updated)
	}
	if resp, _ := do(t, srv, "DELETE", "/api/products/"+p.ID, nil); resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete: %d", resp.StatusCode)
	}
	if resp, _ := do(t, srv, "GET", "/api/products/"+p.ID, nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete: %d", resp.StatusCode)
	}
}

func TestReserveAndRelease(t *testing.T) {
	srv := newServer(t)
	p := create(t, srv, "MUG-01", 3)

	resp, _ := do(t, srv, "POST", "/api/products/"+p.ID+"/reserve", map[string]any{"quantity": 2})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("reserve 2: %d", resp.StatusCode)
	}
	resp, _ = do(t, srv, "POST", "/api/products/"+p.ID+"/reserve", map[string]any{"quantity": 2})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("over-reserve: got %d, want 409", resp.StatusCode)
	}
	resp, _ = do(t, srv, "POST", "/api/products/"+p.ID+"/reserve", map[string]any{"quantity": 0})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("zero quantity: got %d, want 400", resp.StatusCode)
	}
	resp, data := do(t, srv, "POST", "/api/products/"+p.ID+"/release", map[string]any{"quantity": 2})
	var got product.Product
	_ = json.Unmarshal(data, &got)
	if resp.StatusCode != http.StatusOK || got.Stock != 3 {
		t.Fatalf("release: %d stock=%d", resp.StatusCode, got.Stock)
	}
	resp, _ = do(t, srv, "POST", "/api/products/nope/reserve", map[string]any{"quantity": 1})
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown product: got %d, want 404", resp.StatusCode)
	}
}

// TestConcurrentReserveNeverOversells fires 50 parallel reservations at a
// product with 10 units: exactly 10 must succeed.
func TestConcurrentReserveNeverOversells(t *testing.T) {
	srv := newServer(t)
	p := create(t, srv, "HOT-01", 10)

	var wg sync.WaitGroup
	var mu sync.Mutex
	ok := 0
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, _ := do(t, srv, "POST", "/api/products/"+p.ID+"/reserve", map[string]any{"quantity": 1})
			if resp.StatusCode == http.StatusOK {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if ok != 10 {
		t.Fatalf("%d reservations succeeded, want 10", ok)
	}
}
