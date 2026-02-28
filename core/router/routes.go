package router

import (
	"FeedDashboard/app"
	"FeedDashboard/middlewares"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

func Routes(commonServices app.CommonServices, port uint16) *http.Server {

	r := mux.NewRouter()
	r.Use(middlewares.LoggingMiddleware(commonServices.Logger))

	return &http.Server{
		Addr:        fmt.Sprintf(":%d", port),
		Handler:     r,
		ReadTimeout: 15 * time.Second,
		IdleTimeout: 60 * time.Second,
	}
}
