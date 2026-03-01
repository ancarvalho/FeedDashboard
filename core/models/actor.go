package models

import (
	"context"
	"time"

	"github.com/a-h/templ"
)

// WidgetUpdateEvent is the message sent from a Widget to the Orchestrator.
type WidgetUpdateEvent struct {
	WidgetID        string
	Type            string // "update", "error", "toast", "custom"
	Payload         templ.Component
	Error           error
	JSONPayload     any
	CustomEventName string
}

// InteractionPayload carries data about a user interaction.
type InteractionPayload struct {
	WidgetID  string
	Action    string
	Params    map[string]string // URL params or Form values
	Timestamp int64
	// Can add User info here later
}

// InteractionResponse defines the result of an interaction.
type InteractionResponse struct {
	Component    templ.Component // The component to swap (if any)
	ToastMessage string          // Optional toast message
	ModalTitle   string          // Optional new title for an open modal
	Event        string          // Optional client-side event name
	EventPayload any             // Optional client-side event payload
}

// WidgetActor is the new interface for autonomous widgets.
type WidgetActor interface {
	// --- Lifecycle ---

	// Init injects dependencies. Note the 'notifier' channel.
	Init(config WidgetConfig, store WidgetStore, notifier chan<- WidgetUpdateEvent) error

	// Start begins the internal loop/ticker. It should be non-blocking (spawn a goroutine).
	Start(ctx context.Context) error

	// Stop signals the internal loop to terminate.
	Stop() error

	// --- Presentation ---

	// Render returns the current visual state (synchronous). It accepts child components for layout widgets.
	// The 'data' argument is for legacy compatibility; Actors should use their internal state if data is nil.
	Render(ctx context.Context, data any, children []templ.Component) (templ.Component, error)

	// ProcessInteraction processes user actions (Modern).
	// Replaces strict http.ResponseWriter/Request dependency with a clean payload/response struct.
	ProcessInteraction(ctx context.Context, payload InteractionPayload) (*InteractionResponse, error)

	// --- Configuration ---
	GetMeta() WidgetServiceMeta

	// UpdateConfig is called when the user modifies the widget's generic settings (e.g., changing the interval).
	// The Actor must restart its ticker if the interval has changed.
	UpdateConfig(ctx context.Context, config WidgetConfig) error

	// ApplySpecificConfig parses raw form data (from Add/Edit forms) and updates the internal state.
	// This replaces the old CreateSpecificConfiguration/UpdateSpecificConfiguration methods.
	ApplySpecificConfig(ctx context.Context, formData map[string]string) error

	// ForceRefresh triggers an immediate data fetch and update, bypassing the ticker.
	// It returns the recommended next update interval, or 0 to keep the current one.
	ForceRefresh(ctx context.Context) (time.Duration, error)

	// --- Persistence & Portability ---

	// EnsureStorage is called on startup to create necessary DB tables.
	EnsureStorage(ctx context.Context) error

	// Export returns the widget's specific data as a JSON-serializable byte slice.
	Export() ([]byte, error)

	// Import restores the widget's specific data from a JSON byte slice.
	Import(data []byte) error

	// DeleteData removes the specific data associated with this widget instance.
	DeleteData(ctx context.Context) error

	// GetData returns the current specific data struct.
	GetData() any

	// GetLastUpdatedTime returns the unix timestamp (ms) of the last data change.
	GetLastUpdatedTime() int64

	// IsRunning returns true if the actor loop is active.
	IsRunning() bool
		
	WidgetFormFields(data any) templ.Component
}
