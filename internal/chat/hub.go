package chat

import (
	"context"
	"log"
	"sync"
)

type MessageStore interface {
	SaveMessage(ctx context.Context, msg Message) (Message, error)
	RecentMessages(ctx context.Context, room string, limit int) ([]Message, error)
}

type Hub struct {
	store MessageStore

	mu    sync.RWMutex
	rooms map[string]*Room
}

func NewHub(store MessageStore) *Hub {
	return &Hub{
		store: store,
		rooms: make(map[string]*Room),
	}
}

func (h *Hub) Join(roomName string, client *Client) {
	room := h.room(roomName)
	room.register <- client
}

func (h *Hub) Leave(client *Client) {
	room := h.room(client.room)
	room.unregister <- client
}

func (h *Hub) Broadcast(ctx context.Context, msg Message) {
	saved, err := h.store.SaveMessage(ctx, msg)
	if err != nil {
		log.Printf("save message: %v", err)
		return
	}

	h.room(saved.Room).broadcast <- saved
}

func (h *Hub) RecentMessages(ctx context.Context, room string, limit int) ([]Message, error) {
	return h.store.RecentMessages(ctx, room, limit)
}

func (h *Hub) room(name string) *Room {
	h.mu.RLock()
	room := h.rooms[name]
	h.mu.RUnlock()
	if room != nil {
		return room
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	room = h.rooms[name]
	if room != nil {
		return room
	}

	room = NewRoom(name)
	h.rooms[name] = room
	go room.Run()
	return room
}
