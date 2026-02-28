package router

import (
	"FeedDashboard/app"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

func Routes(commonServices app.CommonServices) *http.Server {

	r := mux.NewRouter()
	r.Use(app.LoggingMiddleware(log.Logger))

	return &http.Server{
		Addr:        ":" + *port,
		Handler:     r,
		ReadTimeout: 15 * time.Second,
		IdleTimeout: 60 * time.Second,
	}
}
