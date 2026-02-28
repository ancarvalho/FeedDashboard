package core

import (
	"FeedDashboard/embedded"
	"FeedDashboard/utils"
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"

	"github.com/rs/zerolog/log"
)

func main() {
	logLevel := flag.String("loglevel", "info", "Log level (debug, info, warn, error)")
	flag.Parse()

	utils.InitializeLogger(logLevel)
	manifest := embedded.InitAssets()

	appCtx, cancelApp := context.WithCancel(context.Background())
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Info().Msg("Shutdown signal received, cancelling application context...")
		cancelApp()
	}()
	
	
	
}
