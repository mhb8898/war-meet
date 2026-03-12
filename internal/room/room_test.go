package room

import (
	"testing"
)

func TestRoom_JoinLeave(t *testing.T) {
	r := New()
	if r.PeerCount() != 0 {
		t.Errorf("new room peer count = %d", r.PeerCount())
	}
	// Join with nil conn for test (we only test logic)
	if !r.Join("p1", nil) {
		t.Error("Join p1 failed")
	}
	if r.PeerCount() != 1 {
		t.Errorf("after join peer count = %d", r.PeerCount())
	}
	r.Leave("p1")
	if r.PeerCount() != 0 {
		t.Errorf("after leave peer count = %d", r.PeerCount())
	}
}

func TestRoom_JoinFull(t *testing.T) {
	r := New()
	for i := 0; i < MaxPeersPerRoom; i++ {
		if !r.Join(string(rune('a'+i)), nil) {
			t.Fatalf("Join %d failed", i)
		}
	}
	if r.Join("extra", nil) {
		t.Error("Join when full should return false")
	}
}

func TestRoom_PeerIDs(t *testing.T) {
	r := New()
	r.Join("a", nil)
	r.Join("b", nil)
	ids := r.PeerIDs()
	if len(ids) != 2 {
		t.Errorf("PeerIDs len = %d", len(ids))
	}
	seen := make(map[string]bool)
	for _, id := range ids {
		seen[id] = true
	}
	if !seen["a"] || !seen["b"] {
		t.Error("PeerIDs missing expected ids")
	}
}

func TestHub_GetOrCreate(t *testing.T) {
	h := NewHub()
	r1 := h.GetOrCreate("room1")
	r2 := h.GetOrCreate("room1")
	if r1 != r2 {
		t.Error("GetOrCreate should return same room for same id")
	}
	if r1.PeerCount() != 0 {
		t.Errorf("new room peer count = %d", r1.PeerCount())
	}
}

func TestHub_CreateRoom(t *testing.T) {
	h := NewHub()
	id, r, err := h.CreateRoom()
	if err != nil {
		t.Fatal(err)
	}
	if id == "" || r == nil {
		t.Error("CreateRoom should return non-empty id and room")
	}
	if h.Get(id) != r {
		t.Error("Get should return created room")
	}
}

func TestHub_Delete(t *testing.T) {
	h := NewHub()
	_ = h.GetOrCreate("x")
	h.Delete("x")
	if h.Get("x") != nil {
		t.Error("Get after Delete should return nil")
	}
}
