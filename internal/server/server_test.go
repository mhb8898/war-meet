package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/gorilla/websocket"
	"github.com/war-meet/server/internal/room"
)

func TestAPICreate(t *testing.T) {
	hub := room.NewHub()
	srv := httptest.NewServer(Handler(hub))
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/api/create")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Errorf("status = %d", resp.StatusCode)
	}
	var out struct {
		Room string `json:"room"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if len(out.Room) != 8 {
		t.Errorf("room id len = %d", len(out.Room))
	}
}

func TestWSJoinAndRelay(t *testing.T) {
	hub := room.NewHub()
	srv := httptest.NewServer(Handler(hub))
	defer srv.Close()

	u, _ := url.Parse(srv.URL)
	u.Scheme = "ws"
	u.Path = "/ws"

	// First client joins room "testroom"
	conn1, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn1.Close()
	_ = conn1.WriteJSON(map[string]string{"type": "join", "room": "testroom"})
	var joined1 struct {
		Type   string   `json:"type"`
		PeerID string   `json:"peerId"`
		Peers  []string `json:"peers"`
	}
	if err := conn1.ReadJSON(&joined1); err != nil {
		t.Fatal(err)
	}
	if joined1.Type != "joined" || joined1.PeerID == "" {
		t.Errorf("joined1: type=%s peerId=%s", joined1.Type, joined1.PeerID)
	}

	// Second client joins same room
	conn2, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer conn2.Close()
	_ = conn2.WriteJSON(map[string]string{"type": "join", "room": "testroom"})
	var joined2 struct {
		Type   string   `json:"type"`
		PeerID string   `json:"peerId"`
		Peers  []string `json:"peers"`
	}
	if err := conn2.ReadJSON(&joined2); err != nil {
		t.Fatal(err)
	}
	if joined2.Type != "joined" {
		t.Errorf("joined2 type = %s", joined2.Type)
	}
	// conn1 should receive peer_joined for conn2
	var peerJoined struct {
		Type   string `json:"type"`
		PeerID string `json:"peerId"`
	}
	if err := conn1.ReadJSON(&peerJoined); err != nil {
		t.Fatal(err)
	}
	if peerJoined.Type != "peer_joined" || peerJoined.PeerID != joined2.PeerID {
		t.Errorf("peer_joined: type=%s peerId=%s", peerJoined.Type, peerJoined.PeerID)
	}

	// conn2 sends a message; conn1 should receive it with "from"
	_ = conn2.WriteJSON(map[string]string{"type": "test", "value": "hello"})
	var relayed struct {
		Type  string `json:"type"`
		From  string `json:"from"`
		Value string `json:"value"`
	}
	if err := conn1.ReadJSON(&relayed); err != nil {
		t.Fatal(err)
	}
	if relayed.Type != "test" || relayed.From != joined2.PeerID || relayed.Value != "hello" {
		t.Errorf("relayed: type=%s from=%s value=%s", relayed.Type, relayed.From, relayed.Value)
	}
}
