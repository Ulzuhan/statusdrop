package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/buildinfo"
	"github.com/Ulzuhan/statusdrop/internal/config"
	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/Ulzuhan/statusdrop/internal/handlers"
	"github.com/Ulzuhan/statusdrop/internal/services"
)

func healthEndpointFromEnv() string {
	port := 3468
	if raw := os.Getenv("STATUSDROP_PORT"); raw != "" {
		if p, err := strconv.Atoi(raw); err == nil && p >= 1 && p <= 65535 {
			port = p
		}
	}
	return fmt.Sprintf("http://127.0.0.1:%d/healthz", port)
}

func checkHealth(url string) error {
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck returned HTTP %d", resp.StatusCode)
	}
	return nil
}

func main() {
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println(buildinfo.Version)
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "health" {
		if err := checkHealth(healthEndpointFromEnv()); err != nil {
			os.Exit(1)
		}
		return
	}

	log.Printf("StatusDrop v%s — Dual Public/Admin Status Monitor", buildinfo.Version)

	cfg := config.Load()

	db, err := database.Open(cfg.DBPath)
	if err != nil {
		log.Fatalf("[FATAL] Failed to initialize database: %v", err)
	}
	defer db.Close()

	notifier := services.NewWebhookNotifier(
		cfg.WebhookURL,
		cfg.WebhookSecret,
		time.Duration(cfg.WebhookTimeoutMS)*time.Millisecond,
		cfg.WebhookAllowPrivate,
	)

	router := handlers.NewRouterWithNotifier(cfg, db, auth.NewAuthService(cfg, db), notifier)

	// In-process prober: one goroutine, single writer, stops with the server.
	proberCtx, stopProber := context.WithCancel(context.Background())
	defer stopProber()
	proberDone := make(chan struct{})
	prober := services.NewProber(db,
		time.Duration(cfg.CheckIntervalS)*time.Second,
		time.Duration(cfg.TimeoutMS)*time.Millisecond,
		cfg.FailThreshold, cfg.OKThreshold, cfg.RetentionDays)
	prober.SetAllowPrivateTargets(cfg.AllowPrivateTargets)
	prober.SetNotifier(notifier)
	prober.SetDeploymentFile(cfg.DBPath + ".deployments.json")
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
	notifier.Close()
	services.CloseIdleTransport()
	log.Println("[SHUTDOWN] StatusDrop stopped.")
}
