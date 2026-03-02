package app

import (
	"context"
	"FeedDashboard/models"
	"FeedDashboard/templates/partials"
	"FeedDashboard/utils"
	"sync"
	"time"

	"github.com/a-h/templ"
	"github.com/rs/zerolog"
)

// BaseActor provides common functionality for Widget Actors.
// It handles the ticker loop, synchronization, and event notification.
type BaseActor struct {
	refreshFn func(context.Context) (time.Duration, error)
	Config    models.WidgetConfig
	Meta      models.WidgetServiceMeta
	Notifier  chan<- models.WidgetUpdateEvent
	Store     models.WidgetStore
	Logger    zerolog.Logger

	scheduler     models.Scheduler
	mu            sync.Mutex
	running       bool
	lastFetchTime int64

	// Circuit Breaker
	consecutiveFailures uint8
	totalFailures       uint8
	lastFailureTime     int64
	crashed             bool

	eventBus models.EventBus
}

// InitBase initializes the BaseActor fields.
func (b *BaseActor) InitBase(refreshFn func(context.Context) (time.Duration, error), config models.WidgetConfig, meta models.WidgetServiceMeta, notifier chan<- models.WidgetUpdateEvent) zerolog.Logger {
	b.refreshFn = refreshFn
	b.Config = config
	b.Meta = meta
	b.Notifier = notifier
	b.Logger = zerolog.New(zerolog.NewConsoleWriter()).With().
		Timestamp().
		Str("widget", config.Type).
		Str("id", config.ID).
		Logger()
	return b.Logger
}

// InitBaseWithStore initializes the BaseActor fields with a store.
func (b *BaseActor) InitBaseWithStore(refreshFn func(context.Context) (time.Duration, error), config models.WidgetConfig, meta models.WidgetServiceMeta, store models.WidgetStore, notifier chan<- models.WidgetUpdateEvent) zerolog.Logger {
	b.refreshFn = refreshFn
	b.Config = config
	b.Meta = meta
	b.Store = store
	b.Notifier = notifier
	b.Logger = zerolog.New(zerolog.NewConsoleWriter()).With().
		Timestamp().
		Str("widget", config.Type).
		Str("id", config.ID).
		Logger()
	return b.Logger
}

// InitBaseWithLogger initializes the BaseActor fields with a logger.
func (b *BaseActor) InitBaseWithLogger(refreshFn func(context.Context) (time.Duration, error), config models.WidgetConfig, meta models.WidgetServiceMeta, notifier chan<- models.WidgetUpdateEvent, logger zerolog.Logger) {
	b.refreshFn = refreshFn
	b.Config = config
	b.Meta = meta
	b.Notifier = notifier
	b.Logger = logger
}

// Start begins the background ticker loop using the centralized Scheduler.
// This is a default implementation that calls the provided refresh function.
func (b *BaseActor) Start(ctx context.Context) error {
	if b.refreshFn == nil {
		b.Logger.Error().Msg("BaseActor.refreshFn is nil. Ensure InitBase was called correctly.")
		return nil
	}
	b.StartLoopWithRetry(ctx, b.refreshFn, b.IsDataStale)
	return nil
}

// Stop signals the ticker loop to terminate.
func (b *BaseActor) Stop() error {
	b.mu.Lock()
	if !b.running {
		b.mu.Unlock()
		return nil
	}

	b.Logger.Info().Msg("Stopping ticker loop")

	if b.scheduler != nil {
		b.scheduler.Unregister(b.Config.ID)
		b.running = false
		b.mu.Unlock()
		return nil
	}

	// Fallback cleanup
	b.running = false
	b.mu.Unlock()
	return nil
}

// UpdateConfig is called when the widget's generic settings change.
func (b *BaseActor) UpdateConfig(ctx context.Context, config models.WidgetConfig) error {
	b.mu.Lock()
	oldInterval := b.Config.UpdateInterval
	b.Config = config
	b.mu.Unlock()

	if oldInterval != config.UpdateInterval {
		if b.scheduler != nil {
			interval := time.Duration(config.UpdateInterval) * time.Minute
			b.Logger.Info().Dur("new_interval", interval).Msg("Updating scheduler interval")
			return b.scheduler.UpdateInterval(b.Config.ID, interval)
		}
	}
	return nil
}

// SetStore injects the data store.
func (b *BaseActor) SetStore(s models.WidgetStore) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.Store = s
}

// SetScheduler injects the centralized scheduler.
func (b *BaseActor) SetScheduler(s models.Scheduler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.scheduler = s
}

// SetEventBus injects the event bus.
func (b *BaseActor) SetEventBus(bus models.EventBus) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.eventBus = bus
}

// Publish sends an event to the EventBus.
func (b *BaseActor) Publish(topic string, payload any) {
	b.mu.Lock()
	bus := b.eventBus
	b.mu.Unlock()
	if bus != nil {
		bus.Publish(topic, payload)
	}
}

// Subscribe registers a handler for an event topic.
func (b *BaseActor) Subscribe(pattern string, handler func(any)) {
	b.mu.Lock()
	bus := b.eventBus
	b.mu.Unlock()
	if bus != nil {
		bus.Subscribe(pattern, handler)
	}
}

// GetLastFetchTime returns the timestamp of the last successful data fetch.
func (b *BaseActor) GetLastFetchTime() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.lastFetchTime
}

// SetLastFetchTime updates the timestamp (helper for implementations).
func (b *BaseActor) SetLastFetchTime(t int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.lastFetchTime = t
}

// IsDataStale returns true if the data was fetched more than the update interval ago or never.
func (b *BaseActor) IsDataStale() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	last := b.lastFetchTime
	interval := time.Duration(b.Config.UpdateInterval) * time.Minute
	return interval > 0 && (last == 0 || time.Since(time.Unix(last, 0)) >= interval)
}

// StartLoop starts the background ticker loop using the Scheduler (Compatibility Wrapper).
func (b *BaseActor) StartLoop(ctx context.Context, onTick func()) {
	b.StartLoopWithRetry(ctx, func(context.Context) (time.Duration, error) {
		onTick()
		return 0, nil
	}, b.IsDataStale)
}

// StartLoopWithRetry starts the background ticker loop using the centralized Scheduler.
func (b *BaseActor) StartLoopWithRetry(ctx context.Context, onTick func(context.Context) (time.Duration, error), shouldRunImmediately func() bool) {
	b.mu.Lock()
	if b.running {
		b.Logger.Warn().Msg("StartLoop called but already running")
		b.mu.Unlock()
		return
	}

	interval := time.Duration(b.Config.UpdateInterval) * time.Minute
	if interval <= 0 {
		// b.Logger.Warn().Dur("interval", interval).Msg("Invalid update interval, not starting loop")
		b.mu.Unlock()
		return
	}

	if b.scheduler == nil {
		b.mu.Unlock()
		b.Logger.Error().Msg("Scheduler is not set. Cannot start loop. Ensure WidgetManager injects the scheduler.")
		return
	}

	b.running = true
	b.mu.Unlock()

	b.Logger.Info().Dur("interval", interval).Msg("Scheduling task via Central Scheduler")

	scheduledTask := func(taskCtx context.Context) error {
		// Check Circuit Breaker
		b.mu.Lock()
		if b.crashed {
			b.mu.Unlock()
			return nil // Should handle unregister, but safety check
		}
		b.mu.Unlock()

		// Simple retry logic (max 5 attempts with exponential backoff)
		const maxRetries = 5
		var lastErr error
		var nextInterval time.Duration
		for i := 0; i <= maxRetries; i++ {
			nextInterval, lastErr = onTick(taskCtx)
			if lastErr == nil {
				b.SetLastFetchTime(time.Now().Unix())

				// Reset failures on success
				b.mu.Lock()
				b.consecutiveFailures = 0
				b.mu.Unlock()

				// If we have a smart interval, update the scheduler
				if nextInterval > 0 && b.scheduler != nil {
					b.Logger.Debug().Dur("next_interval", nextInterval).Msg("Applying smart interval to scheduler")
					_ = b.scheduler.UpdateInterval(b.Config.ID, nextInterval)
				}

				return nil // Success
			}

			// Don't retry if it's a permanent error (e.g. 404, 429)
			if utils.IsPermanentError(lastErr) {
				b.Logger.Warn().Err(lastErr).Msg("Permanent error detected, skipping retries")
				break
			}

			if i < maxRetries {
				backoff := time.Duration(2<<i) * time.Second
				b.Logger.Warn().Err(lastErr).Int("attempt", i+1).Dur("backoff", backoff).Msg("Tick failed, retrying...")

				select {
				case <-time.After(backoff):
					// Continue retry loop
				case <-taskCtx.Done():
					return taskCtx.Err()
				}
			}
		}

		b.Logger.Error().Err(lastErr).Msg("Tick failed after retries")

		b.mu.Lock()
		b.consecutiveFailures++
		failures := b.consecutiveFailures
		b.mu.Unlock()

		if failures >= 5 {
			b.tripCircuitBreaker(lastErr)
		}

		return lastErr
	}

	immediate := false
	if shouldRunImmediately != nil && shouldRunImmediately() {
		immediate = true
	}

	if err := b.scheduler.Register(b.Config.ID, interval, scheduledTask, immediate); err != nil {
		b.Logger.Err(err).Msg("Failed to register with scheduler")
	}
}

func (b *BaseActor) tripCircuitBreaker(err error) {
	b.mu.Lock()
	b.crashed = true
	b.lastFailureTime = time.Now().Unix()
	b.totalFailures++
	failures := b.consecutiveFailures
	lastFailure := time.Unix(b.lastFailureTime, 0)
	lastFetch := b.lastFetchTime
	b.mu.Unlock()

	b.Logger.Error().Err(err).Msg("Circuit breaker tripped. Stopping widget.")

	// Unregister/Stop
	if b.scheduler != nil {
		b.scheduler.Unregister(b.Config.ID)
		b.mu.Lock()
		b.running = false
		b.mu.Unlock()
	} else {
		// Stop legacy loop async to avoid blocking
		go b.Stop()
	}

	// If we have previous data, don't replace with crash state.
	// Instead, the normal Render will show the fetchError in the header.
	if lastFetch > 0 {
		if renderer, ok := any(b).(interface {
			Render(context.Context, any, []templ.Component) (templ.Component, error)
		}); ok {
			if comp, err := renderer.Render(context.Background(), nil, nil); err == nil {
				b.PushUpdate(comp)
				return
			}
		}
	}

	// Fallback: Push Crash UI
	b.PushUpdate(partials.WidgetCrashedState(&b.Config, err.Error(), failures, lastFailure))
}

// DeleteData attempts to delete the specific data associated with this widget instance.
func (b *BaseActor) DeleteData(ctx context.Context) error {
	// 1. Try Scoped Delete (no params needed as store is already scoped)
	if s, ok := b.Store.(interface {
		DeleteSpecificWidgetData(ctx context.Context) error
	}); ok {
		b.Logger.Info().Msg("Deleting specific widget data (scoped)")
		return s.DeleteSpecificWidgetData(ctx)
	}

	// 2. Try Unscoped Delete (needs widget type and ID)
	if s, ok := b.Store.(interface {
		DeleteSpecificWidgetData(ctx context.Context, widgetType string, specificDataID string) error
	}); ok {
		b.Logger.Info().Msg("Deleting specific widget data (unscoped)")
		return s.DeleteSpecificWidgetData(ctx, b.Config.Type, b.Config.SpecificConfigID)
	}

	b.Logger.Warn().Msg("Store does not support DeleteSpecificWidgetData")
	return nil
}

// ResetCrash resets the circuit breaker and attempts to restart the widget.
func (b *BaseActor) ResetCrash(ctx context.Context) error {
	b.mu.Lock()
	if !b.crashed {
		b.mu.Unlock()
		return nil
	}
	b.crashed = false
	b.consecutiveFailures = 0
	b.running = false // Allow StartLoop to run again
	b.mu.Unlock()

	b.Logger.Info().Msg("Circuit breaker reset manually. Restarting widget...")

	return b.Start(ctx)
}

// ProcessInteraction is the modern interaction handler.
// BaseActor returns a "Not Implemented" error by default.
func (b *BaseActor) ProcessInteraction(ctx context.Context, payload models.InteractionPayload) (*models.InteractionResponse, error) {
	if payload.Action == "reset_crash" {
		if err := b.ResetCrash(ctx); err != nil {
			return nil, err
		}
		// Return nil response. The widget will push a new update once it refreshes successfully.
		return nil, nil
	}
	return nil, nil
}

// GetLastUpdatedTime returns the unix timestamp of the last data change.
func (b *BaseActor) GetLastUpdatedTime() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.lastFetchTime
}

// IsRunning returns true if the actor loop is active.
func (b *BaseActor) IsRunning() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.running
}

// PushUpdate sends a visual update to the Orchestrator.
func (b *BaseActor) PushUpdate(payload templ.Component) {
	if b.Notifier != nil {
		b.Notifier <- models.WidgetUpdateEvent{
			WidgetID: b.Config.ID,
			Type:     "update",
			Payload:  payload,
		}
	}
}

// PushJSONUpdate sends a JSON payload event to the Orchestrator.
func (b *BaseActor) PushJSONUpdate(eventName string, payload any) {
	if b.Notifier != nil {
		b.Notifier <- models.WidgetUpdateEvent{
			WidgetID:        b.Config.ID,
			Type:            "custom",
			CustomEventName: eventName,
			JSONPayload:     payload,
		}
	}
}

// PushError sends an error event to the Orchestrator.

func (b *BaseActor) PushError(err error) {
	if b.Notifier != nil {
		b.Notifier <- models.WidgetUpdateEvent{
			WidgetID: b.Config.ID,
			Type:     "error",
			Error:    err,
		}
	}
}

// Notify emits a notification via the EventBus, automatically filling in widget-specific metadata.
func (b *BaseActor) Notify(n models.Notification) {
	b.mu.Lock()
	bus := b.eventBus
	b.mu.Unlock()

	if bus == nil {
		b.Logger.Warn().Msg("Notify called but EventBus is not set")
		return
	}

	// Auto-fill metadata
	n.WidgetID = b.Config.ID
	n.Timestamp = time.Now().Unix()

	if n.Icon == "" {
		n.Icon = b.Meta.IconName
	}
	if n.WidgetName == "" {
		n.WidgetName = b.Meta.DisplayName
	}

	if n.ID == "" {
		n.ID = utils.NewID()
	}

	bus.Publish(models.TopicNotification, n)
}

// BroadcastToAll pushes a raw OOB swap or custom event to all connected SSE clients via the Manager.

func (b *BaseActor) BroadcastToAll(payload any) {
	if b.Notifier != nil {
		b.Notifier <- models.WidgetUpdateEvent{
			WidgetID:    b.Config.ID,
			Type:        "broadcast",
			JSONPayload: payload,
		}
	}
}

func (b *BaseActor) WidgetFormFields(data_any any) templ.Component {
	return partials.NoSpecificFormFields()
}
