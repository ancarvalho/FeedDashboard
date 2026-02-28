package models

import "net/http"

type ClientInfo struct {
	ID            string
	DeviceName    string
	RemoteEnabled bool
}

type Broadcaster interface {
	BroadcastToAll(message []byte)
	RegisterClient(w http.ResponseWriter, r *http.Request) error
	BroadcastRawMessage(messageType int, data []byte)
	BroadcastEvent(payload map[string]interface{})
	SendToDevice(targetID string, payload map[string]interface{})
	GetClients() []ClientInfo
	GetConnectionCount() int 
}
