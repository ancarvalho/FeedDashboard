package router

import (
	"FeedDashboard/app"
	"FeedDashboard/embedded"
	"FeedDashboard/handlers"
	"FeedDashboard/middlewares"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"
)

func Routes(commonServices *app.CommonServices, port uint16) *http.Server {

	pageHandlers := handlers.NewPageHandlers(commonServices)
	widgetActionHandlers := handlers.NewWidgetActionHandlers(commonServices)
	eventHandlers := handlers.NewEventHandlers(commonServices)
	deviceHandlers := handlers.NewDeviceHandlers(commonServices)
	pageActionHandlers := handlers.NewPageActionHandlers(commonServices)
	dashboardActionHandlers := handlers.NewDashboardActionHandlers(commonServices)
	systemHandlers := handlers.NewSystemHandlers(commonServices)
	notificationHandlers := handlers.NewNotificationHandlers(commonServices)
	proxyHandlers := handlers.NewProxyHandlers(commonServices)

	r := mux.NewRouter()
	r.Use(middlewares.LoggingMiddleware(commonServices.Logger))

	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", embedded.AssetsHandler()))

	r.HandleFunc("/proxy/image", proxyHandlers.ProxyImage).Methods("GET")
	r.HandleFunc("/system", systemHandlers.SystemDashboard).Methods("GET")
	r.HandleFunc("/health", systemHandlers.HealthCheck).Methods("GET")

	r.HandleFunc("/notifications", notificationHandlers.GetNotifications).Methods("GET")
	r.HandleFunc("/notifications/unread-toggle", notificationHandlers.GetUnreadCount).Methods("GET")
	r.HandleFunc("/notifications/{id}/read", notificationHandlers.MarkAsRead).Methods("POST")
	r.HandleFunc("/notifications/mark-all-read", notificationHandlers.MarkAllAsRead).Methods("POST")
	r.HandleFunc("/notifications/clear", notificationHandlers.ClearAll).Methods("POST")

	r.HandleFunc("/widget/{widget_id}", widgetActionHandlers.RenderSingleWidgetPage).Methods("GET")
	r.HandleFunc("/widgets/parent-options", widgetActionHandlers.GetParentOptionsForPage).Methods("GET")

	r.HandleFunc("/dashboard/export", dashboardActionHandlers.ExportDashboard).Methods("GET")
	r.HandleFunc("/dashboard/import", dashboardActionHandlers.ImportDashboard).Methods("POST")
	r.HandleFunc("/dashboard/import-form", dashboardActionHandlers.GetImportForm).Methods("GET")

	r.HandleFunc("/", pageHandlers.DashboardPage).Methods("GET")
	r.HandleFunc("/page/{page_id}", pageHandlers.DashboardPage).Methods("GET")
	r.HandleFunc("/pages/manage-form", pageActionHandlers.GetManagePagesForm).Methods("GET")
	r.HandleFunc("/pages/nav/{page_id}", pageActionHandlers.GetPageNav).Methods("GET")
	r.HandleFunc("/pages", pageActionHandlers.CreatePage).Methods("POST")
	r.HandleFunc("/pages/order", pageActionHandlers.UpdatePageOrders).Methods("POST")
	r.HandleFunc("/pages/{page_id}", pageActionHandlers.UpdatePage).Methods("PUT")
	r.HandleFunc("/pages/{page_id}", pageActionHandlers.DeletePage).Methods("DELETE")
	r.HandleFunc("/pages/{page_id}/set-default", pageActionHandlers.SetDefaultPage).Methods("POST")

	r.HandleFunc("/widgets/add-form", widgetActionHandlers.GetAddWidgetForm).Methods("GET")
	r.HandleFunc("/widgets/configure-form", widgetActionHandlers.GetConfigureWidgetForm).Methods("GET")
	r.HandleFunc("/widgets", widgetActionHandlers.CreateWidget).Methods("POST")
	r.HandleFunc("/widgets/{widget_id}/edit-form", widgetActionHandlers.GetEditWidgetForm).Methods("GET")
	r.HandleFunc("/widgets/{widget_id}", widgetActionHandlers.UpdateWidget).Methods("PUT")
	r.HandleFunc("/widgets/{widget_id}", widgetActionHandlers.DeleteWidget).Methods("DELETE")
	r.HandleFunc("/widgets/reorder", widgetActionHandlers.ReorderWidgets).Methods("POST")
	r.HandleFunc("/widgets/{widget_id}/force-update", widgetActionHandlers.ForceWidgetUpdate).Methods("POST")
	r.HandleFunc("/widgets/{widget_id}/interact/{interaction_type}", widgetActionHandlers.HandleWidgetInteraction).Methods("POST", "GET")
	r.HandleFunc("/widgets/preview/{widgetType}", widgetActionHandlers.WidgetPreviewPage).Methods("GET")

	r.HandleFunc("/events", eventHandlers.HandleSSE)
	r.HandleFunc("/devices", deviceHandlers.ListDevices).Methods("GET")
	r.HandleFunc("/devices/config-form", deviceHandlers.GetDeviceConfigForm).Methods("GET")
	r.HandleFunc("/devices/{device_id}/command", deviceHandlers.SendCommand).Methods("POST")

	return &http.Server{
		Addr:        fmt.Sprintf(":%d", port),
		Handler:     r,
		ReadTimeout: 15 * time.Second,
		IdleTimeout: 60 * time.Second,
	}
}
