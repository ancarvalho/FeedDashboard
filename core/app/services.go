package app

import (
	"FeedDashboard/embedded"
	"FeedDashboard/models"

	"github.com/rs/zerolog"
)

type CommonServices struct {
	Store         models.Store
	Broadcaster   models.Broadcaster
	WidgetManager *widgetmanager.WidgetManager
	Logger        zerolog.Logger
	assets        embedded.EmbeddedAssets
}

func NewCommonServices(store models.Store)
