package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"blocks/internal/clients"
	"blocks/internal/handlers"
	"blocks/internal/services"
	"blocks/internal/storage"
)

var (
	blockClientAddr = os.Getenv("BLOCK_SERVICE_ADDR")
)

func main() {
	ctx, cancelCtx := context.WithCancel(context.Background())
	defer cancelCtx()

	if len(blockClientAddr) == 0 {
		blockClientAddr = "http://localhost:8080"
	}

	blockCl := clients.NewBlocksClient(blockClientAddr)
	trxStorage := storage.NewTransaction()
	srv := services.NewProcessing(blockCl, trxStorage)

	if err := srv.Run(ctx); err != nil {
		log.Fatalf("run processing service error: %s", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/processTransaction", handlers.ProcessTransaction(srv))

	httpServer := &http.Server{
		Addr:    ":8081",
		Handler: mux,
	}

	go func() {
		log.Println("Starting server on :8081...")
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Graceful shutdown
	waitShutdown(httpServer, cancelCtx)
}

func waitShutdown(httpServer *http.Server, cancelCtx context.CancelFunc) {
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Shutting down server...")

	cancelCtx()

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelShutdown()

	if err := httpServer.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}
