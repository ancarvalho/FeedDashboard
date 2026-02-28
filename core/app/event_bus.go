package app

import (
	"regexp"
	"sync"

	"github.com/rs/zerolog"
)

type subscription struct {
	regex   *regexp.Regexp
	handler func(any)
}

type EventBus struct {
	logger        zerolog.Logger
	subscriptions map[string][]subscription // Key is original pattern for dedupe/management? Or just list.
	mu            sync.RWMutex
}

func NewEventBus(logger zerolog.Logger) *EventBus {
	return &EventBus{
		logger:        logger.With().Str("component", "eventbus").Logger(),
		subscriptions: make(map[string][]subscription),
	}
}

// Subscribe registers a handler for a topic pattern.
// Pattern supports simple wildcards: "market.*.alert"
// Currently using regex conversion for simplicity.
func (eb *EventBus) Subscribe(pattern string, handler func(any)) {
	eb.mu.Lock()
	defer eb.mu.Unlock()

	// Convert simple wildcard pattern to regex
	// "market.*" -> "^market\.[^.]+$" (simplified)
	// For now, let's just support exact match or simple prefix/suffix if needed.
	// Or just treat pattern as Regex string directly? Let's assume pattern is regex for max flexibility.
	
	regexStr := pattern
	// If it doesn't start with ^, wrap it? Let's trust the caller provides valid regex for now
	// or implement a "wildcard to regex" converter if we want user-friendly syntax.
	// Let's implement simple wildcard: * matches any sequence of characters.
	// market.* -> ^market\..*$
	
	// Implementing wildcard conversion:
	// Quote meta characters except *
	quoted := regexp.QuoteMeta(pattern)
	// Replace \* with .*
	regexStr = "^" + string(regexp.MustCompile(`\\*`).ReplaceAllString(quoted, ".*")) + "$"
	
	re, err := regexp.Compile(regexStr)
	if err != nil {
		eb.logger.Error().Err(err).Str("pattern", pattern).Msg("Invalid subscription pattern")
		return
	}

	eb.subscriptions[pattern] = append(eb.subscriptions[pattern], subscription{
		regex:   re,
		handler: handler,
	})
	eb.logger.Debug().Str("pattern", pattern).Msg("Subscribed to event bus")
}

func (eb *EventBus) Publish(topic string, payload any) {
	eb.mu.RLock()
	defer eb.mu.RUnlock()

	// Find all matching subscriptions
	for _, subs := range eb.subscriptions {
		for _, sub := range subs {
			if sub.regex.MatchString(topic) {
				go func(h func(any)) {
					defer func() {
						if r := recover(); r != nil {
							eb.logger.Error().Interface("panic", r).Msg("Panic in event handler")
						}
					}()
					h(payload)
				}(sub.handler)
			}
		}
	}
}

// ScopedBus is a wrapper that restricts a widget's access to the EventBus.
type ScopedBus struct {
	parent *EventBus
	id     string
}

func NewScopedBus(parent *EventBus, id string) *ScopedBus {
	return &ScopedBus{parent: parent, id: id}
}

func (s *ScopedBus) Publish(topic string, payload any) {
	// Enforce namespacing for widget-originated events
	// EXCEPT for the global notification topic which is a permitted system-wide channel
	if topic == "notification.occurred" || topic == "system.alert" {
		s.parent.Publish(topic, payload)
		return
	}

	// For other topics, ensure they are namespaced to the widget
	scopedTopic := "widget." + s.id + "." + topic
	s.parent.Publish(scopedTopic, payload)
}

func (s *ScopedBus) Subscribe(pattern string, handler func(any)) {
	// A widget can subscribe to its own events or permitted global events
	// If the pattern doesn't start with "widget.{id}." or a permitted global prefix, we reject it or scope it.
	if pattern == "notification.occurred" || pattern == "system.alert" {
		s.parent.Subscribe(pattern, handler)
		return
	}

	scopedPattern := "widget." + s.id + "." + pattern
	s.parent.Subscribe(scopedPattern, handler)
}
