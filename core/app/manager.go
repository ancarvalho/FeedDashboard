package app

import (
	"FeedDashboard/models"
	"context"

	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

type fieldState struct {
	LastValue    string
	ForceRefresh bool
}

type activeWidgetState struct {
	models.WidgetActor
	CommonCfg   *models.WidgetConfig
	FieldStates map[string]fieldState
}

type AssetResolver func(originalPath string) string

type WidgetManager struct {
	store         models.Store
	broadcaster   models.Broadcaster
	logger        zerolog.Logger
	activeWidgets map[string]*activeWidgetState
	initializing  map[string]chan struct{} // Tracks widgets currently being initialized
	mu            sync.RWMutex
	appCtx        context.Context
	AssetResolver AssetResolver
	eventChan     chan models.WidgetUpdateEvent
	scheduler     *scheduler.Service
	eventBus      *eventbus.EventBus
	notifications *notifications.Manager
	pauseTimer    *time.Timer
}

func NewWidgetManager(appCtx context.Context, store models.Store, broadcaster models.Broadcaster, logger zerolog.Logger, assetResolver AssetResolver, lockScheduler bool) (*WidgetManager, error) {
	if _, ok := store.(*data.Store); !ok {
		return nil, fmt.Errorf("WidgetManager requires a concrete *data.Store instance")
	}

	sched := scheduler.NewScheduler(logger, 20) // 20 workers
	eb := eventbus.NewEventBus(logger)
	nm := notifications.NewManager(logger, 100, eb, store)

	if lockScheduler {
		sched.SetLocked(true)
	}

	wm := &WidgetManager{
		store:         store,
		broadcaster:   broadcaster,
		logger:        logger.With().Str("component", "widget_manager").Logger(),
		activeWidgets: make(map[string]*activeWidgetState),
		initializing:  make(map[string]chan struct{}),
		appCtx:        appCtx,
		AssetResolver: assetResolver,
		eventChan:     make(chan models.WidgetUpdateEvent, 100), // Buffered channel
		scheduler:     sched,
		eventBus:      eb,
		notifications: nm,
	}

	// Ensure scheduler stops when app context is done
	go func() {
		<-appCtx.Done()
		sched.Stop()
	}()

	go wm.Listen()
	return wm, nil
}

func (wm *WidgetManager) GetSystemStats() map[string]interface{} {
	wm.mu.RLock()
	activeCount := len(wm.activeWidgets)
	wm.mu.RUnlock()

	stats := wm.scheduler.GetStats()
	stats["active_widgets"] = activeCount
	stats["goroutines"] = runtime.NumGoroutine()
	stats["goroutine_breakdown"] = utils.GetGoroutineBreakdown()
	stats["notifications_count"] = len(wm.notifications.GetAll())
	stats["unread_notifications"] = wm.notifications.GetUnreadCount()
	stats["sse_connections"] = wm.broadcaster.GetConnectionCount()

	return stats
}

func (wm *WidgetManager) OnClientConnectionChange(count int) {
	wm.mu.Lock()
	defer wm.mu.Unlock()

	if count == 0 {
		// All clients disconnected. Start a timer to pause the scheduler.
		// We use a delay (e.g. 10 seconds) to avoid flapping during page refreshes or quick reconnections.
		if wm.pauseTimer != nil {
			wm.pauseTimer.Stop()
		}
		wm.pauseTimer = time.AfterFunc(10*time.Second, func() {
			// Re-verify connection count before pausing
			currentCount := -1
			if hub, ok := wm.broadcaster.(interface{ GetConnectionCount() int }); ok {
				currentCount = hub.GetConnectionCount()
			}

			wm.mu.Lock()
			defer wm.mu.Unlock()

			if currentCount == 0 || currentCount == -1 {
				wm.logger.Info().Msg("All SSE clients disconnected for >10s, pausing scheduler")
				wm.scheduler.Pause()
			}
		})
		wm.logger.Debug().Msg("SSE connection count reached 0, scheduled scheduler pause")
	} else {
		// At least one client is connected.
		// Cancel any pending pause timer and resume the scheduler.
		if wm.pauseTimer != nil {
			wm.pauseTimer.Stop()
			wm.pauseTimer = nil
		}
		wm.scheduler.Resume()
	}
}

func (wm *WidgetManager) Listen() {
	wm.logger.Info().Msg("Starting WidgetManager Event Listener")

	// Subscribe to Global System Alerts
	wm.eventBus.Subscribe(models.TopicSystemAlert, func(payload any) {
		if alert, ok := payload.(models.SystemAlertPayload); ok {
			utils.NewEventPayload().
				AddCustomEvent("system_alert", alert).
				BroadcastEvent(wm.broadcaster.BroadcastEvent)
		}
	})

	// Subscribe to Notifications
	wm.eventBus.Subscribe(models.TopicNotification, func(payload any) {
		if n, ok := payload.(models.Notification); ok {
			if added := wm.notifications.Add(n); added {
				// Broadcast the notification to all clients
				utils.NewEventPayload().
					AddCustomEvent("notification_received", n).
					// We can also push a toast for convenience
					AddTriggerToast("info", n.Title+": "+n.Message).
					BroadcastEvent(wm.broadcaster.BroadcastEvent)
			}
		}
	})

	// Subscribe to Notification Count Changes
	wm.eventBus.Subscribe(models.TopicNotificationCount, func(payload any) {
		if count, ok := payload.(int); ok {
			utils.NewEventPayload().
				AddCustomEvent("unread_notification_count", count).
				BroadcastEvent(wm.broadcaster.BroadcastEvent)
		}
	})

	for {
		select {
		case <-wm.appCtx.Done():
			wm.logger.Info().Msg("WidgetManager listener shutting down")
			return
		case event, ok := <-wm.eventChan:
			if !ok {
				return
			}
			func() {
				defer func() {
					if r := recover(); r != nil {
						wm.logger.Error().Interface("panic", r).Str("widget_id", event.WidgetID).Msg("Panic in WidgetManager listener")
					}
				}()

				switch event.Type {
				case "update":
					var sb strings.Builder
					if err := event.Payload.Render(context.Background(), &sb); err != nil {
						wm.logger.Err(err).Str("widget_id", event.WidgetID).Msg("Failed to render payload from event")
						return
					}
					utils.NewEventPayload().
						WithWidgetID(event.WidgetID).
						AddOBBSwap("outerHTML", fmt.Sprintf("#widget-content-%s", event.WidgetID), sb.String()).
						BroadcastEvent(wm.broadcaster.BroadcastEvent)
				case "broadcast":
					// Direct broadcast of pre-formatted payload (map[string]any) or wrap it
					if m, ok := event.JSONPayload.(map[string]interface{}); ok {
						wm.broadcaster.BroadcastEvent(m)
					} else {
						utils.NewEventPayload().
							WithWidgetID(event.WidgetID).
							AddCustomEvent("widget_broadcast", event.JSONPayload).
							BroadcastEvent(wm.broadcaster.BroadcastEvent)
					}

				case "custom":
					utils.NewEventPayload().
						WithWidgetID(event.WidgetID).
						AddCustomEvent(event.CustomEventName, event.JSONPayload).
						BroadcastEvent(wm.broadcaster.BroadcastEvent)

				case "error":
					wm.logger.Err(event.Error).Str("widget_id", event.WidgetID).Msg("Widget Actor reported error")
					// Optionally broadcast error state to UI
				case "toast":
					// Handle toast notifications
				}
			}()
		}
	}
}
