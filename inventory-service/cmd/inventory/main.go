// Command inventory runs the Stockroom inventory API.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/ChumelRamirez/stockroom/inventory-service/internal/httpapi"
	"github.com/ChumelRamirez/stockroom/inventory-service/internal/product"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var store product.Store
	if os.Getenv("STORE") == "memory" {
		log.Warn("using in-memory store; data is lost on restart")
		store = product.NewMemoryStore()
	} else {
		uri := env("MONGO_URI", "mongodb://localhost:27017")
		client, err := mongo.Connect(options.Client().ApplyURI(uri))
		if err != nil {
			return err
		}
		defer client.Disconnect(context.Background())
		initCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		store, err = product.NewMongoStore(initCtx, client, env("MONGO_DB", "stockroom"))
		if err != nil {
			return err
		}
	}

	srv := &http.Server{
		Addr:              ":" + env("PORT", "8081"),
		Handler:           httpapi.New(store, log).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Info("inventory service listening", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}
	// Kubernetes sends SIGTERM before killing a pod: finish in-flight requests.
	log.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
