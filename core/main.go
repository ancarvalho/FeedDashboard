package main

import (
	"FeedDashboard/app"
	"FeedDashboard/data"
	"FeedDashboard/embedded"
	"FeedDashboard/router"
	"FeedDashboard/utils"
	"context"
	"errors"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"

	_ "github.com/ancarvalho/widgets/all"
)

func main() {
	logLevel := flag.String("loglevel", "info", "Log level (debug, info, warn, error)")
	dbPath := flag.String("db", "./dashboard.db", "Path to SQLite database file")
	flag.Parse()

	utils.InitializeLogger(logLevel)

	appCtx, cancelApp := context.WithCancel(context.Background())
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Info().Msg("Shutdown signal received, cancelling application context...")
		cancelApp()
	}()

	manifest := embedded.InitAssets()

	store, err := data.NewStore(*dbPath, log.Logger)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize data store")
	}
	defer store.Close()

	if err := store.EnsureSchema(); err != nil {
		log.Fatal().Err(err).Msg("Failed to ensure database schema")
	}

	hub := app.NewSSEHub(log.Logger)
	go hub.Run(appCtx)

	widgetMgr, err := app.NewWidgetManager(appCtx, store, hub, log.Logger, false, manifest.GetHashedPath)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to initialize widget manager")
	}

	go func() {
		if err := widgetMgr.LoadAndInitializeAllWidgets(appCtx); err != nil {
			log.Err(err).Msg("Failed to load and initialize widgets for default user")
		}
	}()

	commonServices := &app.CommonServices{
		Store:         store,
		Broadcaster:   hub,
		WidgetManager: widgetMgr,
		Logger:        log.Logger,
		Assets:        manifest,
	}

	srv := router.Routes(commonServices, 9090)

	go func() {
		log.Info().Msgf("Server listening on http://localhost:%s", 9090)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("ListenAndServe error")
		}
	}()

	<-appCtx.Done()
	log.Info().Msg("Shutting down server and services...")

	// Create a dedicated shutdown context with a longer timeout
	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancelShutdown()

	var wg sync.WaitGroup
	wg.Add(2)

	// Shutdown HTTP Server
	go func() {
		defer wg.Done()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Err(err).Msg("Server shutdown failed")
		} else {
			log.Info().Msg("HTTP server closed")
		}
	}()

	// Shutdown Widget Manager
	go func() {
		defer wg.Done()
		widgetMgr.StopAndRemoveAllWidgets(shutdownCtx)
		log.Info().Msg("Widget manager shutdown complete")
	}()

	// Wait for both to finish or timeout
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Info().Msg("Graceful shutdown complete")
	case <-shutdownCtx.Done():
		log.Warn().Msg("Shutdown timed out, forcing exit")
		// Force close the server if shutdown timed out
		_ = srv.Close()
	}
	log.Info().Msg("Server exited")

}
