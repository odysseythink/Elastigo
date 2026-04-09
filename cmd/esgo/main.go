package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/odysseythink/Elastigo/internal/config"
	"github.com/odysseythink/Elastigo/internal/rest"
	"github.com/odysseythink/Elastigo/internal/server"
	"github.com/odysseythink/Elastigo/internal/security"
)

func main() {
	cfg := config.FromEnv()

	srv := server.New(cfg)

	// Register all REST handlers (cluster API gets config via a separate call).
	rest.RegisterClusterAPIWithConfig(srv.Router(), srv.Indices, cfg)
	rest.RegisterCatAPI(srv.Router(), srv.Indices)
	rest.RegisterStubAPIs(srv.Router())
	rest.RegisterIndexAPI(srv.Router(), srv.Indices)
	rest.RegisterSearchAPI(srv.Router(), srv.Indices, srv.ScrollStore)
	rest.RegisterMSearchAPI(srv.Router(), srv.Indices, srv.ScrollStore)
	rest.RegisterMGetAPI(srv.Router(), srv.Indices)
	rest.RegisterScrollAPI(srv.Router(), srv.ScrollStore)
	rest.RegisterBulkAPI(srv.Router(), srv.Indices, srv.IngestService)
	rest.RegisterDocumentAPI(srv.Router(), srv.Indices, srv.IngestService)
	rest.RegisterCountAPI(srv.Router(), srv.Indices)
	rest.RegisterFieldCapsAPI(srv.Router(), srv.Indices)
	rest.RegisterAliasAPI(srv.Router(), srv.Indices)
	rest.RegisterReindexAPI(srv.Router(), srv.Indices)
	rest.RegisterUpdateByQueryAPI(srv.Router(), srv.Indices)
	rest.RegisterDeleteByQueryAPI(srv.Router(), srv.Indices)
	rest.RegisterTemplateAPI(srv.Router(), srv.Indices)
	rest.RegisterIngestAPI(srv.Router(), srv.IngestService)
	rest.RegisterSnapshotAPI(srv.Router(), srv.Indices, srv.SnapshotService)
	rest.RegisterILMAPI(srv.Router(), srv.ILMService)
	rest.RegisterAnalyzeAPI(srv.Router(), srv.Indices)
	rest.RegisterWatcherAPI(srv.Router(), srv.WatcherService)
	rest.RegisterSQLAPI(srv.Router())

	// Register security API if auth is enabled (or always, so it's accessible).
	if srv.UserStore == nil {
		// Create a transient store for the security API even when auth is disabled,
		// so the endpoints are available. Use a fresh store (no enforcement).
		rest.RegisterSecurityAPI(srv.Router(), security.NewUserStore())
	} else {
		rest.RegisterSecurityAPI(srv.Router(), srv.UserStore)
	}

	// Graceful shutdown on SIGINT/SIGTERM.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-quit
		fmt.Println("esgo: shutting down...")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			fmt.Fprintf(os.Stderr, "esgo: shutdown error: %v\n", err)
		}
	}()

	fmt.Printf("esgo: listening on :%d (cluster=%s node=%s transport=:%d)\n",
		cfg.HTTPPort, cfg.ClusterName, cfg.NodeName, cfg.TransportPort)

	if err := srv.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Fprintf(os.Stderr, "esgo: server error: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("esgo: stopped")
}
