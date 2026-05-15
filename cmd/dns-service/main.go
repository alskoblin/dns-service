package main

import (
	"context"
	"dns-service/internal/di"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	app, err := di.NewApp()
	if err != nil {
		log.Fatalf("creating app: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)

	go func() {
		log.Println("app started on localhost:8080")

		if err := app.Run(ctx); err != nil {
			errCh <- err
			return
		}

		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		log.Println("shutdown signal received")
	case err := <-errCh:
		if err != nil {
			log.Fatalf("running app: %v", err)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := app.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("stopping app: %v", err)
	}

	log.Println("app stopped")
}
