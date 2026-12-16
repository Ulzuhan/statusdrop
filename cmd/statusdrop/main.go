package main

import (
	"context"
	"fmt"
	"github.com/Ulzuhan/statusdrop/internal/domains"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/Ulzuhan/statusdrop/internal/auth"
	"github.com/Ulzuhan/statusdrop/internal/buildinfo"
	"github.com/Ulzuhan/statusdrop/internal/config"
	"github.com/Ulzuhan/statusdrop/internal/database"
	"github.com/Ulzuhan/statusdrop/internal/handlers"
	"github.com/Ulzuhan/statusdrop/internal/services"
	"github.com/Ulzuhan/statusdrop/internal/spaces"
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

	var sender *services.WorkspaceSender
	var store *spaces.Store
	if cfg.Workspaces {
		if !cfg.IsOIDCConfigured() || cfg.AdminGroup == "" {
			log.Fatal("Workspaces require OIDC and a dedicated admin group")
		}
		if cfg.RequiredGroup != "" && strings.EqualFold(cfg.AdminGroup, cfg.RequiredGroup) {
			log.Fatal("Workspace access and administration must be separate groups")
		}
		store, err = spaces.Open(cfg.DBPath + ".spaces.db")
		if err != nil {
			log.Fatal(err)
		}
		defer store.Close()
		sender, err = services.NewWorkspaceSender(cfg.PublicURL, cfg.DevMode)
		if err != nil {
			log.Fatal(err)
		}
		store.EnableMail(sender.EmailEnabled())
	}
	var dm *domains.Manager
	var public *http.Server
	if addr := os.Getenv("STATUSDROP_DOMAIN_LISTEN"); addr != "" {
		host, _, e := net.SplitHostPort(addr)
		if e != nil || !net.ParseIP(host).IsLoopback() || store == nil {
			log.Fatal("domain listener requires workspaces and a loopback address")
		}
		dm, err = domains.Open(store.ProbeDB().DB, cfg.DomainGrants)
		if err != nil {
			log.Fatal(err)
		}
		public = &http.Server{Addr: addr, Handler: handlers.NewPublicDomains(cfg, store, dm), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second}
	}
	router := handlers.NewRouterWithDomains(cfg, db, auth.NewAuthService(cfg, db), notifier, store, dm)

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
	var workers sync.WaitGroup
	if public != nil {
		go func() {
			if err := public.ListenAndServe(); err != nil && err != http.ErrServerClosed {
				log.Fatal(err)
			}
		}()
		workers.Go(func() { dm.Run(proberCtx) })
	}
	workers.Go(func() { prober.Start(proberCtx) })
	if store != nil {
		// User input never inherits installation-only egress, webhooks or deployment overrides.
		tenants := services.NewProber(store.ProbeDB(), time.Duration(cfg.CheckIntervalS)*time.Second, time.Duration(cfg.TimeoutMS)*time.Millisecond, cfg.FailThreshold, cfg.OKThreshold, cfg.RetentionDays)
		tenants.SetAutoResolvePolicy(store.CanAutoResolve)
		workers.Go(func() { tenants.Start(proberCtx) })
		workers.Go(func() { store.Run(proberCtx, sender.Send) })
	}
	go func() { workers.Wait(); close(proberDone) }()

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
	if public != nil {
		_ = public.Shutdown(ctx)
	}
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
