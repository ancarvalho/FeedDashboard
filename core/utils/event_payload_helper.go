package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type EventPayload struct {
	payload map[string]interface{}
}

func NewEventPayload() *EventPayload {
	return &EventPayload{
		payload: make(map[string]interface{}),
	}
}

func (e *EventPayload) AddTrigger(eventName string) *EventPayload {
	e.payload[eventName] = ""
	return e
}

func (e *EventPayload) AddCustomEvent(eventName string, details any) *EventPayload {
	e.payload[eventName] = details
	return e
}

func (e *EventPayload) AddWidgetUpdatedEvent(pageID, widgetID, html string) *EventPayload {
	return e.AddCustomEvent("widgetUpdated", map[string]interface{}{
		"pageId":         pageID,
		"targetSelector": fmt.Sprintf("#widget-%s", widgetID),
		"html":           html,
	})
}

func (e *EventPayload) AddWidgetAddedEvent(pageID string, parentID *string, html string) *EventPayload {
	var parentSelector string
	if parentID != nil {
		parentSelector = "#widget-content-" + *parentID
	} else {
		parentSelector = fmt.Sprintf("#dashboard-root-container-%s", pageID)
	}
	return e.AddCustomEvent("widgetAdded", map[string]interface{}{
		"pageId":         pageID,
		"parentSelector": parentSelector,
		"html":           html,
	})
}

func (e *EventPayload) AddRemoveElementEvent(pageID, target string) *EventPayload {
	e.AddCustomEvent("removeElement",
		map[string]interface{}{
			"pageId":         pageID,
			"targetSelector": target,
		},
	)
	return e
}

func (e *EventPayload) AddWidgetMovedEvent(oldPageID, newPageID, widgetID string, newParentID *string, newOrder uint) *EventPayload {
	var parentSelector string
	if newParentID != nil {
		parentSelector = "#widget-content-" + *newParentID
	} else {
		parentSelector = fmt.Sprintf("#dashboard-root-container-%s", newPageID)
	}
	return e.AddCustomEvent("widgetMoved", map[string]interface{}{
		"oldPageId":      oldPageID,
		"newPageId":      newPageID,
		"widgetSelector": "#widget-" + widgetID,
		"parentSelector": parentSelector,
		"newIndex":       newOrder - 1,
	})
}

func (e *EventPayload) AddWidgetReorderedEvent(pageID string, parentID *string, orderedIDs []string) *EventPayload {
	var parentSelector string
	if parentID != nil {
		parentSelector = "#widget-content-" + *parentID
	} else {
		parentSelector = fmt.Sprintf("#dashboard-root-container-%s", pageID)
	}
	return e.AddCustomEvent("widgetReordered", map[string]interface{}{
		"pageId":         pageID,
		"parentSelector": parentSelector,
		"orderedIds":     orderedIDs,
	})
}

func (e *EventPayload) WithWidgetID(id string) *EventPayload {
	e.payload["widgetId"] = id
	return e
}

func (e *EventPayload) AddLoadAssetsEvent(scriptPath, stylesheetPath string) *EventPayload {
	if scriptPath == "" && stylesheetPath == "" {
		return e
	}
	e.AddCustomEvent("loadAssets",
		map[string]interface{}{
			"scriptPath":     scriptPath,
			"stylesheetPath": stylesheetPath,
		},
	)
	return e
}

func (e *EventPayload) AddOBBSwap(style, target, html string) *EventPayload {
	e.payload["oobSwap"] = map[string]interface{}{
		"swapStyle": style,
		"target":    target,
		"html":      html,
	}
	return e
}

func (e *EventPayload) AddTriggerToast(toastType, message string) *EventPayload {
	e.payload["showToast"] = map[string]interface{}{
		"type":    toastType,
		"message": message,
	}
	return e
}

func (e *EventPayload) AddOpenModal(title string) *EventPayload {
	e.payload["openModal"] = map[string]string{"title": title}
	return e
}

func (e *EventPayload) AddCloseModal() *EventPayload {
	e.payload["closeModal"] = ""
	return e
}

func (e *EventPayload) AddPagesReorderedEvent(orderedPageIDs []string) *EventPayload {
	return e.AddCustomEvent("pagesReordered", map[string]interface{}{
		"orderedIds": orderedPageIDs,
	})
}

func (e *EventPayload) BroadcastEvent(f func(payload map[string]interface{})) {
	f(e.payload)
}

func (e *EventPayload) ToMap() map[string]interface{} {
	return e.payload
}

func (e *EventPayload) SendHXTrigger(w http.ResponseWriter) {
	jsonPayload, _ := json.Marshal(e.payload)
	w.Header().Set("HX-Trigger", string(jsonPayload))
}

func (e *EventPayload) SendHXTriggerAfterSwap(w http.ResponseWriter) {
	jsonPayload, _ := json.Marshal(e.payload)
	w.Header().Set("HX-Trigger-After-Swap", string(jsonPayload))
}

func SendToastEvent(w http.ResponseWriter, toastType, message string) {
	NewEventPayload().AddTriggerToast(toastType, message).SendHXTrigger(w)
}

func SendOpenModal(w http.ResponseWriter, title string) {
	NewEventPayload().AddOpenModal(title).SendHXTrigger(w)
}

func SendCloseModal(w http.ResponseWriter) {
	NewEventPayload().AddCloseModal().SendHXTriggerAfterSwap(w)
}
