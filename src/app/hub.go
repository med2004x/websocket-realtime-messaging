package app

import (
	"sync"

	"github.com/gorilla/websocket"
)

type Hub struct {
	mu    sync.RWMutex
	rooms map[string]map[*websocket.Conn]struct{}
}

func NewHub() *Hub {
	return &Hub{rooms: make(map[string]map[*websocket.Conn]struct{})}
}

func (hub *Hub) Register(room string, conn *websocket.Conn) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if _, exists := hub.rooms[room]; !exists {
		hub.rooms[room] = make(map[*websocket.Conn]struct{})
	}
	hub.rooms[room][conn] = struct{}{}
}

func (hub *Hub) Unregister(room string, conn *websocket.Conn) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	if peers, exists := hub.rooms[room]; exists {
		delete(peers, conn)
		if len(peers) == 0 {
			delete(hub.rooms, room)
		}
	}
}

func (hub *Hub) Broadcast(room string, payload []byte, sender *websocket.Conn) {
	hub.mu.RLock()
	peers := hub.rooms[room]
	hub.mu.RUnlock()
	for peer := range peers {
		if peer == sender {
			continue
		}
		_ = peer.WriteMessage(websocket.TextMessage, payload)
	}
}

func (hub *Hub) RoomCounts() map[string]int {
	hub.mu.RLock()
	defer hub.mu.RUnlock()
	result := make(map[string]int, len(hub.rooms))
	for room, peers := range hub.rooms {
		result[room] = len(peers)
	}
	return result
}
