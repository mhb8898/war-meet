package room

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	MaxPeersPerRoom = 10
	MaxMessageSize  = 256 * 1024 // 256 KB
	writeTimeout    = 2 * time.Second
)

type Peer struct {
	ID      string
	Conn    *websocket.Conn
	WriteMu sync.Mutex
}

type Room struct {
	mu    sync.RWMutex
	peers map[string]*Peer
}

func New() *Room {
	return &Room{
		peers: make(map[string]*Peer),
	}
}

func (r *Room) Join(peerID string, conn *websocket.Conn) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.peers) >= MaxPeersPerRoom {
		return false
	}
	r.peers[peerID] = &Peer{ID: peerID, Conn: conn}
	return true
}

func (r *Room) Leave(peerID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.peers, peerID)
}

func (r *Room) PeerCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.peers)
}

// BroadcastToOthers sends the message to every peer except fromID.
// Uses a short write deadline so a slow consumer never blocks the sender's read loop.
func (r *Room) BroadcastToOthers(fromID string, message []byte, isBinary bool) {
	r.mu.RLock()
	peers := make([]*Peer, 0, len(r.peers))
	for _, p := range r.peers {
		if p.ID != fromID {
			peers = append(peers, p)
		}
	}
	r.mu.RUnlock()

	msgType := websocket.TextMessage
	if isBinary {
		msgType = websocket.BinaryMessage
	}
	for _, p := range peers {
		p.WriteMu.Lock()
		_ = p.Conn.SetWriteDeadline(time.Now().Add(writeTimeout))
		_ = p.Conn.WriteMessage(msgType, message)
		p.WriteMu.Unlock()
	}
}

// BroadcastToAll sends the message to every peer in the room (including sender).
func (r *Room) BroadcastToAll(message []byte, isBinary bool) {
	r.mu.RLock()
	peers := make([]*Peer, 0, len(r.peers))
	for _, p := range r.peers {
		peers = append(peers, p)
	}
	r.mu.RUnlock()

	msgType := websocket.TextMessage
	if isBinary {
		msgType = websocket.BinaryMessage
	}
	for _, p := range peers {
		p.WriteMu.Lock()
		_ = p.Conn.SetWriteDeadline(time.Now().Add(writeTimeout))
		_ = p.Conn.WriteMessage(msgType, message)
		p.WriteMu.Unlock()
	}
}

func (r *Room) PeerIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	ids := make([]string, 0, len(r.peers))
	for id := range r.peers {
		ids = append(ids, id)
	}
	return ids
}
