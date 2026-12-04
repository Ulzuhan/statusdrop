package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/config"
	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/Ulzuhan/statusdrop/internal/handlers"
	"github.com/Ulzuhan/statusdrop/internal/services"
)

func main() {
	log.Println("StatusDrop v0.4.16 — Production Hardened Release (Security, Concurrency & Zero-JS UI)")

	cfg := config.Load()

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize database: %v", err)
	}
	defer db.Close()

	router := handlers.NewRouter(cfg, db, auth.NewAuthService(cfg, db))

	// In-process prober: one goroutine, single writer, stops with the server.
	proberCtx, stopProber := context.WithCancel(context.Background())
	defer stopProber()
	proberDone := make(chan struct{})
	prober := services.NewProber(db,
		time.Duration(cfg.CheckIntervalS)*time.Second,
		time.Duration(cfg.TimeoutMS)*time.Millisecond,
		cfg.FailThreshold, cfg.OKThreshold, cfg.RetentionDays)
	go func() {
		defer close(proberDone)
		prober.Start(proberCtx)
	}()

	addr := fmt.Sprintf("%s:%d", cfg.Host, cfg.Port)
	server := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("[HTTP] StatusDrop listening on http://%s (public URL: %s)", addr, cfg.PublicURL)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[FATAL] HTTP server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	log.Println("[SHUTDOWN] Shutting down StatusDrop...")
	stopProber()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		log.Printf("[SHUTDOWN] Forced: %v", err)
	}

	select {
	case <-proberDone:
	case <-time.After(5 * time.Second):
		log.Println("[SHUTDOWN] Timed out waiting for prober to stop.")
	}
	services.CloseIdleTransport()
	log.Println("[SHUTDOWN] StatusDrop stopped.")
}
