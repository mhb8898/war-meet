package server

import (
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/war-meet/server/internal/room"
	"github.com/war-meet/server/internal/shortid"
)

//go:embed web
var webFS embed.FS

const (
	readLimit      = room.MaxMessageSize
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingInterval   = 30 * time.Second
	maxMessageSize = room.MaxMessageSize
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin:     func(r *http.Request) bool { return true },
}

func Handler(hub *room.Hub) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/create", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		roomID, _, err := hub.CreateRoom()
		if err != nil {
			http.Error(w, `{"error":"failed to create room"}`, http.StatusInternalServerError)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]string{"room": roomID})
	})

	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		conn.SetReadLimit(readLimit)
		_ = conn.SetReadDeadline(time.Now().Add(pongWait))
		conn.SetPongHandler(func(string) error {
			_ = conn.SetReadDeadline(time.Now().Add(pongWait))
			return nil
		})

		_, raw, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var joinMsg struct {
			Type string `json:"type"`
			Room string `json:"room"`
		}
		if err := json.Unmarshal(raw, &joinMsg); err != nil || joinMsg.Type != "join" || joinMsg.Room == "" {
			_ = writeJSON(conn, map[string]string{"type": "error", "message": "first message must be { type: 'join', room: '<id>' }"})
			return
		}
		roomID := strings.TrimSpace(joinMsg.Room)
		if len(roomID) > 32 {
			_ = writeJSON(conn, map[string]string{"type": "error", "message": "invalid room id"})
			return
		}

		peerID, err := shortid.Generate()
		if err != nil {
			_ = writeJSON(conn, map[string]string{"type": "error", "message": "server error"})
			return
		}

		rum := hub.GetOrCreate(roomID)
		if !rum.Join(peerID, conn) {
			_ = writeJSON(conn, map[string]string{"type": "error", "message": "room is full"})
			return
		}
		defer func() {
			rum.Leave(peerID)
			rum.BroadcastToOthers(peerID, mustJSON(map[string]interface{}{
				"type":   "peer_left",
				"peerId": peerID,
			}), false)
			if rum.PeerCount() == 0 {
				hub.Delete(roomID)
			}
		}()

		rum.BroadcastToOthers(peerID, mustJSON(map[string]interface{}{
			"type":   "peer_joined",
			"peerId": peerID,
		}), false)

		peers := rum.PeerIDs()
		_ = writeJSON(conn, map[string]interface{}{
			"type":   "joined",
			"peerId": peerID,
			"peers":  peers,
		})

		// Ping ticker keeps the connection alive and detects dead peers.
		ticker := time.NewTicker(pingInterval)
		defer ticker.Stop()
		go func() {
			for range ticker.C {
				conn.SetWriteDeadline(time.Now().Add(writeWait))
				if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
					return
				}
			}
		}()

		for {
			msgType, raw, err := conn.ReadMessage()
			if err != nil {
				return
			}
			if len(raw) > maxMessageSize {
				continue
			}
			if msgType == websocket.TextMessage {
				var envelope map[string]interface{}
				if err := json.Unmarshal(raw, &envelope); err != nil {
					continue
				}
				envelope["from"] = peerID
				rum.BroadcastToOthers(peerID, mustJSON(envelope), false)
			} else if msgType == websocket.BinaryMessage {
				if len(raw) == 0 {
					continue
				}
				if len(peerID) > 255 {
					continue
				}
				header := make([]byte, 2+len(peerID))
				header[0] = 1
				header[1] = byte(len(peerID))
				copy(header[2:], []byte(peerID))
				packet := append(header, raw...)
				rum.BroadcastToOthers(peerID, packet, true)
			}
		}
	})

	webRoot, _ := fs.Sub(webFS, "web")
	fileServer := http.FileServer(http.FS(webRoot))
	mux.Handle("/js/", fileServer)
	mux.Handle("/css/", fileServer)

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && !strings.HasPrefix(r.URL.Path, "/r/") {
			name := strings.TrimPrefix(r.URL.Path, "/")
			if name == "" {
				name = "."
			}
			f, err := webRoot.Open(name)
			if err == nil {
				defer f.Close()
				if stat, _ := f.Stat(); stat != nil && !stat.IsDir() {
					w.Header().Set("Content-Type", contentType(stat.Name()))
					_, _ = io.Copy(w, f)
					return
				}
			}
		}
		index, _ := webRoot.Open("index.html")
		if index == nil {
			http.NotFound(w, r)
			return
		}
		defer index.Close()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.Copy(w, index)
	})

	return mux
}

func writeJSON(conn *websocket.Conn, v interface{}) error {
	_ = conn.SetWriteDeadline(time.Now().Add(writeWait))
	return conn.WriteJSON(v)
}

func mustJSON(v interface{}) []byte {
	b, _ := json.Marshal(v)
	return b
}

func contentType(name string) string {
	if strings.HasSuffix(name, ".js") {
		return "application/javascript"
	}
	if strings.HasSuffix(name, ".css") {
		return "text/css"
	}
	if strings.HasSuffix(name, ".html") {
		return "text/html; charset=utf-8"
	}
	return "application/octet-stream"
}
