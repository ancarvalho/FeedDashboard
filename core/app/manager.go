package app

import (
	"FeedDashboard/data"
	"FeedDashboard/models"
	"FeedDashboard/templates/partials"
	"FeedDashboard/utils"
	"context"
	"errors"
	"net/http"
	"reflect"

	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/a-h/templ"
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

type SchedulableActor interface {
	SetScheduler(s models.Scheduler)
}

type BusAwareActor interface {
	SetEventBus(bus models.EventBus)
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
	eventChan     chan models.WidgetUpdateEvent
	scheduler     *Scheduler
	eventBus      *EventBus
	Notifications *NotificationManager
	pauseTimer    *time.Timer
	AssetResolver AssetResolver
}

func NewWidgetManager(appCtx context.Context, store models.Store, broadcaster models.Broadcaster, logger zerolog.Logger, lockScheduler bool, assetResolver AssetResolver) (*WidgetManager, error) {
	if _, ok := store.(*data.Store); !ok {
		return nil, fmt.Errorf("WidgetManager requires a concrete *data.Store instance")
	}

	scheduler := NewScheduler(logger, 20) // 20 workers
	eb := NewEventBus(logger)
	nm := NewNotificationManager(logger, 100, eb, store)

	if lockScheduler {
		scheduler.SetLocked(true)
	}

	wm := &WidgetManager{
		store:         store,
		broadcaster:   broadcaster,
		logger:        logger.With().Str("component", "widget_manager").Logger(),
		activeWidgets: make(map[string]*activeWidgetState),
		initializing:  make(map[string]chan struct{}),
		appCtx:        appCtx,
		eventChan:     make(chan models.WidgetUpdateEvent, 100), // Buffered channel
		scheduler:     scheduler,
		eventBus:      eb,
		Notifications: nm,
		AssetResolver: assetResolver,
	}

	// Ensure scheduler stops when app context is done
	go func() {
		<-appCtx.Done()
		scheduler.Stop()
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
	stats["notifications_count"] = len(wm.Notifications.GetAll())
	stats["unread_notifications"] = wm.Notifications.GetUnreadCount()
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
			if added := wm.Notifications.Add(n); added {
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
				}
			}()
		}
	}
}

func (wm *WidgetManager) LoadAndInitializeAllWidgets(ctx context.Context) error {
	wm.logger.Debug().Msg("Loading and initializing all widgets for user")
	widgetConfigs, err := wm.store.GetWidgetConfigs(ctx)
	if err != nil {
		return fmt.Errorf("loading widget configs: %w", err)
	}
	if len(widgetConfigs) == 0 {
		wm.logger.Debug().Msg("No widgets found for user.")
		return nil
	}

	// Use a worker pool to limit concurrency during startup
	numWorkers := 10
	if len(widgetConfigs) < numWorkers {
		numWorkers = len(widgetConfigs)
	}

	processor := func(ctx context.Context, index int, cfg *models.WidgetConfig) (struct{}, error) {
		if err := wm.initializeWidgetInstance(cfg); err != nil {
			wm.logger.Err(err).
				Str("Name", cfg.Name).
				Str("type", cfg.Type).
				Str("widget_id", cfg.ID).
				Msg("Failed to initialize widget instance")
			return struct{}{}, err
		}
		return struct{}{}, nil
	}

	// Wait for all initializations to complete (or time out)
	done := make(chan struct{})
	go func() {
		_, _ = utils.NewParallelManager[*models.WidgetConfig, struct{}]().
			WithInputs(widgetConfigs).
			WithProcessor(processor).
			WithMaxWorkers(numWorkers).
			Execute(ctx)
		close(done)
	}()

	select {
	case <-done:
		wm.logger.Debug().Int("count", len(wm.activeWidgets)).Msg("Finished loading widgets")
	case <-time.After(60 * time.Second): // Increased timeout to 60s
		wm.logger.Warn().Msg("Widget initialization timed out after 60s")
	case <-ctx.Done():
		return ctx.Err()
	}

	return nil
}

func (wm *WidgetManager) initializeWidgetInstance(commonConfig *models.WidgetConfig) error {
	wm.mu.Lock()
	if _, exists := wm.activeWidgets[commonConfig.ID]; exists {
		wm.mu.Unlock()
		return nil
	}

	// Check if already being initialized
	if waitChan, ok := wm.initializing[commonConfig.ID]; ok {
		wm.mu.Unlock()
		<-waitChan // Wait for other goroutine to finish
		return nil
	}

	// Mark as initializing
	waitChan := make(chan struct{})
	wm.initializing[commonConfig.ID] = waitChan
	wm.mu.Unlock()

	// Ensure we signal completion and remove from initializing map
	defer func() {
		wm.mu.Lock()
		delete(wm.initializing, commonConfig.ID)
		wm.mu.Unlock()
		close(waitChan)
	}()

	meta, ok := models.GetWidgetMeta(commonConfig.Type)
	if !ok {
		return fmt.Errorf("unknown widget type '%s' for widget ID '%s'", commonConfig.Type, commonConfig.ID)
	}

	actor := meta.ServiceFactory()

	// Create a scoped store for this widget
	scopedStore := data.NewScopedStore(wm.store, commonConfig.Type, commonConfig.SpecificConfigID)

	// 1. Initialize Actor (Injects config, store, and notifier)
	if err := actor.Init(*commonConfig, scopedStore, wm.eventChan); err != nil {
		return fmt.Errorf("actor init failed: %w", err)
	}

	// 2. Ensure its storage exists (After Init so store is available)
	if err := actor.EnsureStorage(wm.appCtx); err != nil {
		wm.logger.Err(err).Str("type", commonConfig.Type).Msg("Actor EnsureStorage failed")
	}

	// Inject Scheduler if supported
	if schedActor, ok := actor.(SchedulableActor); ok {
		schedActor.SetScheduler(wm.scheduler)
	}

	// Inject EventBus if supported
	if busActor, ok := actor.(BusAwareActor); ok {
		busActor.SetEventBus(NewScopedBus(wm.eventBus, commonConfig.ID))
	}

	// 3. Start Actor
	if err := actor.Start(wm.appCtx); err != nil {
		return fmt.Errorf("actor start failed: %w", err)
	}

	// 4. Register in active widgets
	fieldStates := make(map[string]fieldState)
	if meta.ConfigFieldsFn != nil {
		// Use initial data if available to populate last known values
		var initialData any
		if actor.GetData() != nil {
			initialData = actor.GetData()
		} else if meta.InitialDataFn != nil {
			initialData = meta.InitialDataFn()
		}

		fields := meta.ConfigFieldsFn(initialData)
		for _, f := range fields {
			valStr := ""
			if f.DefaultValue != nil {
				valStr = fmt.Sprintf("%v", f.DefaultValue)
			}
			fieldStates[f.Name] = fieldState{
				LastValue:    valStr,
				ForceRefresh: f.ForceRefreshAfterChange,
			}
		}
	}

	wm.mu.Lock()
	wm.activeWidgets[commonConfig.ID] = &activeWidgetState{
		WidgetActor: actor,
		CommonCfg:   commonConfig,
		FieldStates: fieldStates,
	}
	wm.mu.Unlock()

	wm.logger.Debug().
		Str("Name", commonConfig.Name).
		Str("type", commonConfig.Type).
		Str("widget_id", commonConfig.ID).
		Msg("Widget Actor initialized")
	return nil
}

func (wm *WidgetManager) StopAndRemoveAllWidgets(ctx context.Context) {
	wm.mu.Lock()
	defer wm.mu.Unlock()
	wm.logger.Debug().Msg("Stopping and removing all active widget instances")

	type stopJob struct {
		id    string
		actor models.WidgetActor
	}
	var jobs []stopJob
	for id, state := range wm.activeWidgets {
		jobs = append(jobs, stopJob{id: id, actor: state.WidgetActor})
		delete(wm.activeWidgets, id)
	}

	processor := func(ctx context.Context, index int, job stopJob) (struct{}, error) {
		// We use a shorter timeout for each individual actor stop
		// to ensure we don't hang the entire manager
		stopCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()

		done := make(chan struct{})
		go func() {
			_ = job.actor.Stop()
			close(done)
		}()

		select {
		case <-done:
			// Stopped successfully
		case <-stopCtx.Done():
			wm.logger.Warn().Str("widget_id", job.id).Msg("Timed out waiting for widget actor to stop")
		case <-ctx.Done():
			// Parent context cancelled
		}
		return struct{}{}, nil
	}

	// Wait for all goroutines to finish or the main shutdown context to expire
	done := make(chan struct{})
	go func() {
		_, _ = utils.NewParallelManager[stopJob, struct{}]().
			WithInputs(jobs).
			WithProcessor(processor).
			Execute(ctx)
		close(done)
	}()

	select {
	case <-done:
		wm.logger.Debug().Msg("All active widget instances stopped and removed")
	case <-ctx.Done():
		wm.logger.Warn().Msg("StopAndRemoveAllWidgets timed out or was cancelled")
	}
}

func (wm *WidgetManager) GetActiveWidget(widgetID string) (*activeWidgetState, bool) {
	wm.mu.RLock()
	defer wm.mu.RUnlock()
	service, exists := wm.activeWidgets[widgetID]
	return service, exists
}

func (wm *WidgetManager) StartActiveWidget(ctx context.Context, widgetID string) error {
	state, ok := wm.GetActiveWidget(widgetID)
	if !ok {
		return fmt.Errorf("widget %s not active", widgetID)
	}
	actor := state.WidgetActor
	if !actor.IsRunning() {
		return actor.Start(wm.appCtx)
	}
	return nil
}

func (wm *WidgetManager) AddWidget(ctx context.Context, pageID, widgetType string, parentID *string, name string, gridColSpan uint8, updateInterval uint, specificFormData map[string]string) (*models.WidgetConfig, error) {
	meta, ok := models.GetWidgetMeta(widgetType)
	if !ok {
		return nil, fmt.Errorf("unknown widget type: %s", widgetType)
	}

	maxOrder, err := wm.store.GetMaxWidgetOrderForParent(ctx, pageID, parentID)
	if err != nil {
		return nil, fmt.Errorf("failed get max order for parent %v: %w", parentID, err)
	}

	widgetID := utils.NewID()
	commonConfig := models.NewWidgetConfig(widgetID, name, widgetType, pageID, parentID, widgetID, uint(maxOrder+1), gridColSpan, true, updateInterval)
	if commonConfig.GridColumnSpan <= 0 {
		commonConfig.GridColumnSpan = meta.DefaultGridColSpan
	}

	// --- Actor Path ---
	actor := meta.ServiceFactory()

	// 1. Save Common Config first (needed for Actor ID)
	if err := wm.store.CreateWidgetConfig(ctx, commonConfig); err != nil {
		return nil, fmt.Errorf("failed to save common widget config: %w", err)
	}

	// 2. Initialize Actor (Start it)
	if err := wm.initializeWidgetInstance(commonConfig); err != nil {
		_ = wm.store.DeleteWidgetConfig(ctx, commonConfig.ID)
		return nil, fmt.Errorf("failed to initialize actor: %w", err)
	}

	// 3. Apply Specific Config (Validation & Persistence)
	state, exists := wm.GetActiveWidget(widgetID)
	if !exists {
		_ = wm.store.DeleteWidgetConfig(ctx, commonConfig.ID)
		return nil, fmt.Errorf("actor failed to start after initialization")
	}

	// Use the active instance from state, which is already initialized
	actor = state.WidgetActor

	if err := actor.ApplySpecificConfig(ctx, specificFormData); err != nil {
		_ = actor.Stop()
		wm.mu.Lock()
		delete(wm.activeWidgets, widgetID)
		wm.mu.Unlock()
		_ = wm.store.DeleteWidgetConfig(ctx, commonConfig.ID)
		return nil, fmt.Errorf("failed to apply specific config: %w", err)
	}

	// Update FieldStates with actual values from creation
	for k, v := range specificFormData {
		if fs, ok := state.FieldStates[k]; ok {
			fs.LastValue = v
			state.FieldStates[k] = fs
		}
	}

	// 4. Force a refresh now to ensure we have the very first data before broadcasting
	// This helps the initial render actually show something
	if _, err := actor.ForceRefresh(ctx); err != nil {
		wm.logger.Warn().Err(err).Msg("Initial force refresh during AddWidget failed (continuing)")
	}

	// 5. Broadcast creation to clients (renders initial state)
	wm.broadcastWidgetUpdate(ctx, commonConfig.ID, true)

	wm.logger.Info().Str("id", widgetID).Msg("Added Widget (Actor)")
	return commonConfig, nil
}

func (wm *WidgetManager) UpdateWidget(ctx context.Context, widgetID, newName string, newGridColSpan uint8, newUpdateInterval uint, newHideHeaderState *bool, specificFormData map[string]string, newParentID *string, newPageID string) (*models.WidgetConfig, error) {
	state, exists := wm.GetActiveWidget(widgetID)
	if !exists {
		return nil, fmt.Errorf("widget %s not active for update", widgetID)
	}
	currentCommonConfig := state.CommonCfg

	parentIsChanging := (newParentID != nil && (currentCommonConfig.ParentID == nil || *newParentID != *currentCommonConfig.ParentID)) || (newParentID == nil && currentCommonConfig.ParentID != nil) || (newPageID != currentCommonConfig.PageID)
	if parentIsChanging {
		if err := wm.moveWidgetToBottom(ctx, newPageID, widgetID, newParentID); err != nil {
			return nil, fmt.Errorf("failed to move widget during update: %w", err)
		}
	}

	needsCommonUpdateInDB := false

	if newName != "" && currentCommonConfig.Name != newName {
		currentCommonConfig.Name = newName
		needsCommonUpdateInDB = true
	}
	if newGridColSpan > 0 && currentCommonConfig.GridColumnSpan != newGridColSpan {
		if newGridColSpan > 5 {
			newGridColSpan = 5
		}
		currentCommonConfig.GridColumnSpan = newGridColSpan
		needsCommonUpdateInDB = true
	}
	if newUpdateInterval >= 0 && currentCommonConfig.UpdateInterval != newUpdateInterval {
		currentCommonConfig.UpdateInterval = newUpdateInterval
		needsCommonUpdateInDB = true
	}
	if newHideHeaderState != nil && currentCommonConfig.HideHeaderInViewMode != *newHideHeaderState {
		currentCommonConfig.HideHeaderInViewMode = *newHideHeaderState
		needsCommonUpdateInDB = true
	}

	// --- Actor Path ---
	actor := state.WidgetActor

	if needsCommonUpdateInDB {
		if err := wm.store.UpdateWidgetConfig(ctx, currentCommonConfig); err != nil {
			return nil, fmt.Errorf("failed to save updated common widget config: %w", err)
		}

		// If interval changed and using scheduler, we might need to update the scheduler interval.
		// However, UpdateConfig in BaseActor handles restarting the ticker.
		// But BaseActor should also support updating the scheduler if used.
		// BaseActor.UpdateConfig just restarts the loop. StartLoop handles re-registration.

		// Notify actor of config change
		if err := actor.UpdateConfig(wm.appCtx, *currentCommonConfig); err != nil {
			wm.logger.Err(err).Msg("Actor UpdateConfig failed")
		}
	}

	if specificFormData != nil {
		// Detect changes and if any require force refresh
		anySpecificChanged := false
		fullRefreshNeeded := false

		for k, v := range specificFormData {
			fs, exists := state.FieldStates[k]
			if !exists {
				// Unknown field, ignore as per user requirement (fields are known at start)
				continue
			}

			if fs.LastValue != v {
				anySpecificChanged = true
				if fs.ForceRefresh {
					fullRefreshNeeded = true
				}
				fs.LastValue = v
				state.FieldStates[k] = fs
			}
		}

		if anySpecificChanged {
			if err := actor.ApplySpecificConfig(ctx, specificFormData); err != nil {
				return nil, fmt.Errorf("actor specific update failed: %w", err)
			}

			if fullRefreshNeeded {
				// Run refresh in background so the UI doesn't block waiting for API calls
				go func() {
					bgCtx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
					defer cancel()
					if _, err := actor.ForceRefresh(bgCtx); err != nil {
						wm.logger.Err(err).Str("widget_id", widgetID).Msg("Post-update refresh failed")
					}
				}()
			} else {
				// Only parameters changed that don't need a new fetch, just broadcast the new UI state
				wm.broadcastWidgetUpdate(ctx, widgetID, false)
			}
		}
	}
	return currentCommonConfig, nil
}

func (wm *WidgetManager) DeleteWidget(ctx context.Context, widgetID string) error {
	commonCfg, err := wm.store.GetWidgetConfig(ctx, widgetID)
	if err != nil {
		if errors.Is(err, data.ErrNotFound) {
			return nil
		}
		return fmt.Errorf("get config for widget %s before delete: %w", widgetID, err)
	}

	// 1. Recursively delete children first
	children, err := wm.store.GetWidgetConfigsByExistingParentID(ctx, widgetID)
	if err == nil {
		for _, child := range children {
			if err := wm.DeleteWidget(ctx, child.ID); err != nil {
				wm.logger.Err(err).Str("child_id", child.ID).Msg("Failed to delete child widget during cascade")
			}
		}
	}

	// 2. Stop and Cleanup Actor
	wm.mu.Lock()
	state, exists := wm.activeWidgets[widgetID]
	var actor models.WidgetActor
	if exists {
		actor = state.WidgetActor
		// Remove from active map immediately
		delete(wm.activeWidgets, widgetID)
	}
	wm.mu.Unlock()

	// If we have an active actor, stop and delete its specific data
	if actor != nil {
		_ = actor.Stop()
		if err := actor.DeleteData(ctx); err != nil {
			wm.logger.Err(err).Str("id", widgetID).Msg("Failed to delete specific widget data via actor")
		}
	} else {
		// Not active, try to instantiate temporary actor to cleanup specific data
		meta, hasMeta := models.GetWidgetMeta(commonCfg.Type)
		if hasMeta {
			tempActor := meta.ServiceFactory()
			dummyChan := make(chan models.WidgetUpdateEvent)
			// Init is needed to inject config/store for data deletion
			if err := tempActor.Init(*commonCfg, wm.store, dummyChan); err == nil {
				if err := tempActor.DeleteData(ctx); err != nil {
					wm.logger.Err(err).Str("id", widgetID).Msg("Failed to delete specific widget data via temp actor")
				}
			}
		}
	}

	// 3. Delete Common Config from DB
	if err := wm.store.DeleteWidgetConfig(ctx, widgetID); err != nil {
		return fmt.Errorf("delete common config for %s: %w", widgetID, err)
	}

	// 4. Notify UI to remove element
	utils.NewEventPayload().
		AddRemoveElementEvent(commonCfg.PageID, fmt.Sprintf("#widget-%s", widgetID)).
		BroadcastEvent(wm.broadcaster.BroadcastEvent)

	wm.logger.Debug().
		Str("Name", commonCfg.Name).
		Str("type", commonCfg.Type).
		Str("widget_id", commonCfg.ID).
		Msg("Widget deleted and broadcasted")
	return nil
}

func (wm *WidgetManager) MoveWidget(ctx context.Context, newPageID string, widgetID string, newParentID *string, newOrder uint, orderedWidgetIDs []string) error {
	state, exists := wm.GetActiveWidget(widgetID)
	if !exists {
		return fmt.Errorf("widget %s not active for move", widgetID)
	}

	oldPageID := state.CommonCfg.PageID
	if err := wm.store.UpdateWidgetParentAndOrder(ctx, widgetID, newPageID, newParentID, orderedWidgetIDs); err != nil {
		wm.logger.Err(err).
			Str("Name", state.CommonCfg.Name).
			Str("type", state.CommonCfg.Type).
			Str("widget_id", state.CommonCfg.ID).
			Msg("Failed to delete specific widget data")
		return fmt.Errorf("store update for widget move failed: %w", err)
	}

	state.CommonCfg.PageID = newPageID
	state.CommonCfg.ParentID = newParentID
	state.CommonCfg.WidgetOrder = newOrder

	utils.NewEventPayload().
		AddWidgetMovedEvent(oldPageID, newPageID, widgetID, newParentID, newOrder).
		BroadcastEvent(wm.broadcaster.BroadcastEvent)
	wm.logger.Debug().
		Str("Name", state.CommonCfg.Name).
		Str("type", state.CommonCfg.Type).
		Str("widget_id", state.CommonCfg.ID).
		Msg("Broadcast widget move OOB event")
	return nil
}

func (wm *WidgetManager) moveWidgetToBottom(ctx context.Context, newPageID string, widgetID string, newParentID *string) error {
	state, exists := wm.GetActiveWidget(widgetID)
	if !exists {
		return fmt.Errorf("widget %s not active for move", widgetID)
	}

	oldPageID := state.CommonCfg.PageID
	maxOrder, err := wm.store.GetMaxWidgetOrderForParent(ctx, newPageID, newParentID)
	if err != nil {
		wm.logger.Err(err).
			Str("Name", state.CommonCfg.Name).
			Str("type", state.CommonCfg.Type).
			Str("widget_id", state.CommonCfg.ID).
			Msg("moveWidgetToBottom: failed to retrieve MaxWidgetOrder")
		return fmt.Errorf("moveWidgetToBottom: failed to retrieve MaxWidgetOrder %s", widgetID)
	}

	if err := wm.store.MoveWidget(ctx, newPageID, widgetID, newParentID, maxOrder+1); err != nil {
		wm.logger.Err(err).
			Str("Name", state.CommonCfg.Name).
			Str("type", state.CommonCfg.Type).
			Str("widget_id", state.CommonCfg.ID).
			Msg("moveWidgetToBottom: failed to move widget to the bottom")
		return fmt.Errorf("moveWidgetToBottom: failed to move widget to the bottom: %w", err)
	}

	state.CommonCfg.ParentID = newParentID
	utils.NewEventPayload().
		AddWidgetMovedEvent(oldPageID, newPageID, widgetID, newParentID, maxOrder+1).
		BroadcastEvent(wm.broadcaster.BroadcastEvent)
	wm.logger.Debug().
		Str("Name", state.CommonCfg.Name).
		Str("type", state.CommonCfg.Type).
		Str("widget_id", state.CommonCfg.ID).
		Msg("Broadcast widget move OOB event")
	return nil
}

func (wm *WidgetManager) ReorderWidgetsInParent(ctx context.Context, newPageID string, parentID *string, orderedWidgetIDs []string) error {
	if err := wm.store.UpdateWidgetOrdersForParent(ctx, newPageID, parentID, orderedWidgetIDs); err != nil {
		return fmt.Errorf("store update for reorder failed: %w", err)
	}

	for i, id := range orderedWidgetIDs {
		if state, ok := wm.GetActiveWidget(id); ok {
			state.CommonCfg.WidgetOrder = uint(i + 1)
		}
	}

	utils.NewEventPayload().
		AddWidgetReorderedEvent(newPageID, parentID, orderedWidgetIDs).
		BroadcastEvent(wm.broadcaster.BroadcastEvent)
	return nil
}

func (wm *WidgetManager) renderWidgetToString(ctx context.Context, widgetID string) (string, error) {
	rendered, err := wm.GetWidgetRendered(ctx, widgetID)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	if err := rendered.Render(ctx, &sb); err != nil {
		return "", err
	}
	return sb.String(), nil
}

func (wm *WidgetManager) HandleWidgetInteraction(w http.ResponseWriter, r *http.Request, widgetID, interactionType string) (*models.InteractionResponse, error) {
	state, exists := wm.GetActiveWidget(widgetID)
	if !exists {
		return nil, fmt.Errorf("widget %s not active for interaction", widgetID)
	}

	actor := state.WidgetActor

	if err := r.ParseForm(); err != nil {
		return nil, fmt.Errorf("failed to parse form: %w", err)
	}

	payload := models.InteractionPayload{
		WidgetID:  widgetID,
		Action:    interactionType,
		Params:    make(map[string]string),
		Timestamp: time.Now().Unix(),
	}

	for k, v := range r.Form {
		if len(v) > 0 {
			payload.Params[k] = v[0]
		}
	}

	resp, err := actor.ProcessInteraction(r.Context(), payload)
	if err == nil && resp == nil {
		// If ProcessInteraction returns nil, it might be offloading to a goroutine
		// or it might be a legacy widget that hasn't implemented it yet.

		// If nil, we assume the actor might be processing asynchronously
		// and will push an update via wm.eventChan later.
		return nil, nil
	}
	return resp, err
}

func (wm *WidgetManager) ForceUpdate(ctx context.Context, widgetID string) error {
	state, exists := wm.GetActiveWidget(widgetID)
	if !exists {
		return errors.New("widget not active")
	}

	actor := state.WidgetActor

	go func() {
		bgCtx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()

		if _, err := actor.ForceRefresh(bgCtx); err != nil {
			wm.logger.Err(err).Str("widget_id", widgetID).Msg("Force refresh failed")
		}
	}()
	return nil
}

func (wm *WidgetManager) GetWidgetRendered(ctx context.Context, widgetID string) (templ.Component, error) {
	state, exists := wm.GetActiveWidget(widgetID)

	if exists {
		// Ensure it's running (JIT start)
		if err := wm.StartActiveWidget(ctx, widgetID); err != nil {
			wm.logger.Err(err).Str("id", widgetID).Msg("Failed to start widget JIT")
		}
	}

	if !exists {
		commonCfgDB, dbErr := wm.store.GetWidgetConfig(ctx, widgetID)
		if dbErr != nil {
			return nil, fmt.Errorf("widget %s config not found for render: %w", widgetID, dbErr)
		}
		wm.logger.Warn().
			Str("Name", commonCfgDB.Name).
			Str("type", commonCfgDB.Type).
			Str("widget_id", commonCfgDB.ID).
			Msg("Widget not active, JIT init for render.")

		meta, ok := models.GetWidgetMeta(commonCfgDB.Type)
		if !ok {
			wm.logger.Err(errors.New("Failed to get widget meta")).
				Str("Name", commonCfgDB.Name).
				Str("type", commonCfgDB.Type).
				Str("widget_id", commonCfgDB.ID).
				Msg("Unknown widget type")
			return partials.WidgetChromeWithMeta(commonCfgDB, models.WidgetServiceMeta{}, partials.WidgetErrorState(commonCfgDB, "Unknown widget type"), "", 0), nil
		}

		if initErr := wm.initializeWidgetInstance(commonCfgDB); initErr != nil {
			wm.logger.Err(initErr).
				Str("Name", commonCfgDB.Name).
				Str("type", commonCfgDB.Type).
				Str("widget_id", commonCfgDB.ID).
				Msg("Failed to initialize widget")
			return partials.WidgetChromeWithMeta(commonCfgDB, meta, partials.WidgetErrorState(commonCfgDB, "Failed to initialize widget"), "", 0), nil
		}
		state, _ = wm.GetActiveWidget(widgetID)

		// Ensure it's running (JIT start)
		if err := wm.StartActiveWidget(ctx, widgetID); err != nil {
			wm.logger.Err(err).Str("id", widgetID).Msg("Failed to start widget JIT after init")
		}
	}

	commonConfig := state.CommonCfg
	meta := state.GetMeta()

	coreContent, fetchError, lastUpdatedTime, err := wm.getWidgetCoreContent(ctx, state)
	if err != nil {
		wm.logger.Err(err).
			Str("Name", commonConfig.Name).
			Str("type", commonConfig.Type).
			Str("widget_id", commonConfig.ID).
			Msg("Could not Get Widget Core Content")
		return partials.WidgetChromeWithMeta(commonConfig, meta, partials.WidgetErrorState(commonConfig, err.Error()), "", 0), nil
	}
	wm.logger.Debug().
		Str("Name", commonConfig.Name).
		Str("type", commonConfig.Type).
		Str("widget_id", commonConfig.ID).
		Msg("Rendered Widget")
	return partials.WidgetChromeWithMeta(commonConfig, meta, coreContent, fetchError, lastUpdatedTime), nil
}

func (wm *WidgetManager) getWidgetCoreContent(ctx context.Context, state *activeWidgetState) (comp templ.Component, fetchError string, lastUpdatedTime int64, err error) {
	defer func() {
		if r := recover(); r != nil {
			wm.logger.Error().Interface("panic", r).Str("widget_id", state.CommonCfg.ID).Msg("Panic during widget render preparation")
			comp = partials.WidgetErrorState(state.CommonCfg, fmt.Sprintf("Render Panic: %v", r))
			err = nil // We recovered and provided an error component
		}
	}()

	commonConfig := state.CommonCfg
	meta := state.GetMeta()

	// Try to extract status from the Actor's internal state via reflection
	serviceVal := reflect.ValueOf(state.WidgetActor)
	if serviceVal.Kind() == reflect.Ptr {
		serviceVal = serviceVal.Elem()
	}
	// Try to find data field, preferring exported "Data"
	dataField := serviceVal.FieldByName("Data")
	if !dataField.IsValid() {
		dataField = serviceVal.FieldByName("data")
	}

	if dataField.IsValid() {
		// Inspect the data struct
		if f := dataField.FieldByName("FetchError"); f.IsValid() && f.Kind() == reflect.String && f.CanInterface() {
			fetchError = f.String()
		}

		if f := dataField.FieldByName("LastUpdatedTime"); f.IsValid() && f.Kind() == reflect.Int64 && f.CanInt() {
			lastUpdatedTime = f.Int()
		}
	}

	// Fallback to Actor's internal time if not found in data
	if lastUpdatedTime == 0 {
		lastUpdatedTime = state.GetLastUpdatedTime()
	}

	var childComponents []templ.Component
	if meta.IsLayout {
		childConfigs, err := wm.store.GetWidgetConfigsByExistingParentID(ctx, commonConfig.ID)
		if err != nil {
			return nil, "", 0, fmt.Errorf("failed to load child widgets: %w", err)
		}
		for _, childCfg := range childConfigs {
			childComp, err := wm.GetWidgetRendered(ctx, childCfg.ID)
			if err != nil {
				wm.logger.Err(err).
					Str("Name", commonConfig.Name).
					Str("type", commonConfig.Type).
					Str("widget_id", commonConfig.ID).
					Str("child_id", childCfg.ID).
					Str("parent_id", commonConfig.ID).
					Msg("Failed to render child widget")
				childMeta, _ := models.GetWidgetMeta(childCfg.Type)
				childComp = partials.WidgetChromeWithMeta(childCfg, childMeta, partials.WidgetErrorState(childCfg, "Child failed to load"), "", 0)
			}
			childComponents = append(childComponents, childComp)
		}
	}

	component, err := state.Render(ctx, nil, childComponents)
	return component, fetchError, lastUpdatedTime, err
}

func (wm *WidgetManager) broadcastWidgetUpdate(ctx context.Context, widgetID string, isNew bool) {
	renderedHTML, err := wm.renderWidgetToString(ctx, widgetID)
	if err != nil {
		wm.logger.Err(err).
			Str("widget_id", widgetID).
			Msg("Failed to render widget for broadcast")
		return
	}

	state, ok := wm.GetActiveWidget(widgetID)
	if !ok {
		wm.logger.Error().Str("widget_id", widgetID).Msg("Cannot broadcast update for inactive widget")
		return
	}

	payload := utils.NewEventPayload()

	pageID := state.CommonCfg.PageID
	if isNew {
		meta := state.GetMeta()
		var hashedScript, hashedStyle string
		if wm.AssetResolver != nil {
			if meta.ScriptPath != "" {
				hashedScript = wm.AssetResolver(fmt.Sprintf("widgets/%s", meta.ScriptPath))
			}
			if meta.StylesheetPath != "" {
				hashedStyle = wm.AssetResolver(fmt.Sprintf("widgets/%s", meta.StylesheetPath))
			}
		}

		payload.
			AddWidgetAddedEvent(pageID, state.CommonCfg.ParentID, renderedHTML).
			AddLoadAssetsEvent(hashedScript, hashedStyle)
		wm.logger.Debug().
			Str("Name", state.CommonCfg.Name).
			Str("type", state.CommonCfg.Type).
			Str("widget_id", widgetID).
			Str("page_id", pageID).
			Msg("Broadcasted new widget event")
	} else {
		payload.AddWidgetUpdatedEvent(pageID, widgetID, renderedHTML)
		wm.logger.Debug().
			Str("Name", state.CommonCfg.Name).
			Str("type", state.CommonCfg.Type).
			Str("widget_id", widgetID).
			Msg("Broadcasted widget update OOB event")
	}
	payload.BroadcastEvent(wm.broadcaster.BroadcastEvent)
}

func (wm *WidgetManager) GetResolvedAssets(widgetType string) (map[string]bool, map[string]bool) {
	var scripts, styles = make(map[string]bool, 0), make(map[string]bool, 0)

	meta, ok := models.GetWidgetMeta(widgetType)
	if !ok {
		return nil, nil
	}

	if wm.AssetResolver != nil {
		if meta.ScriptPath != "" {
			scripts[meta.ScriptPath] = true
		}
		if meta.StylesheetPath != "" {
			styles[meta.StylesheetPath] = true
		}
	}

	return scripts, styles
}

func (wm *WidgetManager) GetWidgetRecursiveIDs(ctx context.Context, widgetID string) ([]string, error) {
	ids := []string{widgetID}

	state, exists := wm.GetActiveWidget(widgetID)
	if !exists {
		// Just to check if it's a layout
		cfg, err := wm.store.GetWidgetConfig(ctx, widgetID)
		if err != nil {
			return ids, nil
		}
		meta, ok := models.GetWidgetMeta(cfg.Type)
		if !ok || !meta.IsLayout {
			return ids, nil
		}
	} else if !state.GetMeta().IsLayout {
		return ids, nil
	}

	// It's a layout, get children
	childConfigs, err := wm.store.GetWidgetConfigsByExistingParentID(ctx, widgetID)
	if err != nil {
		return ids, nil
	}

	for _, child := range childConfigs {
		childIDs, _ := wm.GetWidgetRecursiveIDs(ctx, child.ID)
		ids = append(ids, childIDs...)
	}

	return ids, nil
}

func (wm *WidgetManager) GetWidgetRecursiveAssets(ctx context.Context, widgetID string, scripts map[string]bool, styles map[string]bool) {
	state, exists := wm.GetActiveWidget(widgetID)
	var meta models.WidgetServiceMeta
	var isLayout bool

	if !exists {
		cfg, err := wm.store.GetWidgetConfig(ctx, widgetID)
		if err != nil {
			return
		}
		m, ok := models.GetWidgetMeta(cfg.Type)
		if !ok {
			return
		}
		meta = m
		isLayout = m.IsLayout
	} else {
		meta = state.GetMeta()
		isLayout = meta.IsLayout
	}

	resolve := func(path string) string {
		if wm.AssetResolver != nil {
			return wm.AssetResolver(path)
		}
		return path
	}

	if meta.ScriptPath != "" {
		scripts[resolve(meta.ScriptPath)] = true
	}
	if meta.StylesheetPath != "" {
		styles[resolve(meta.StylesheetPath)] = true
	}

	if isLayout {
		childConfigs, _ := wm.store.GetWidgetConfigsByExistingParentID(ctx, widgetID)
		for _, child := range childConfigs {
			wm.GetWidgetRecursiveAssets(ctx, child.ID, scripts, styles)
		}
	}
}

func (wm *WidgetManager) GetWidgetCurrentData(widgetID string) any {
	wm.mu.RLock()
	defer wm.mu.RUnlock()
	state, exists := wm.activeWidgets[widgetID]
	if !exists {
		return nil
	}

	return state.GetData()
}


func (wm *WidgetManager) GetWidgetFormField(widgetID string) templ.Component {
	wm.mu.RLock()
	defer wm.mu.RUnlock()
	state, exists := wm.activeWidgets[widgetID]
	if !exists {
		return nil
	}

	return state.WidgetFormFields(state.GetData())
}
