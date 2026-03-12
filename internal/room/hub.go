package room

import (
	"sync"

	"github.com/war-meet/server/internal/shortid"
)

// Hub holds all rooms by ID.
type Hub struct {
	mu    sync.RWMutex
	rooms map[string]*Room
}

// NewHub creates a new hub.
func NewHub() *Hub {
	return &Hub{
		rooms: make(map[string]*Room),
	}
}

// CreateRoom generates a new room ID, creates the room, and returns the ID. Retries on collision.
func (h *Hub) CreateRoom() (string, *Room, error) {
	for i := 0; i < 5; i++ {
		id, err := shortid.Generate()
		if err != nil {
			return "", nil, err
		}
		h.mu.Lock()
		if _, exists := h.rooms[id]; exists {
			h.mu.Unlock()
			continue
		}
		r := New()
		h.rooms[id] = r
		h.mu.Unlock()
		return id, r, nil
	}
	return "", nil, shortid.ErrCollision
}

// GetOrCreate returns the room for the given ID, creating it if it doesn't exist.
func (h *Hub) GetOrCreate(roomID string) *Room {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r, ok := h.rooms[roomID]; ok {
		return r
	}
	r := New()
	h.rooms[roomID] = r
	return r
}

// Get returns the room if it exists.
func (h *Hub) Get(roomID string) *Room {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.rooms[roomID]
}

// Delete removes a room (e.g. when last peer leaves).
func (h *Hub) Delete(roomID string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.rooms, roomID)
}
