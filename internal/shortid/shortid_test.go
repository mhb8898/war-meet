package shortid

import (
	"testing"
)

func TestGenerate_Length(t *testing.T) {
	id, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	if len(id) != Length {
		t.Errorf("len(id) = %d, want %d", len(id), Length)
	}
}

func TestGenerate_Charset(t *testing.T) {
	allowed := make(map[rune]bool)
	for _, r := range Alphabet {
		allowed[r] = true
	}
	for i := 0; i < 100; i++ {
		id, err := Generate()
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range id {
			if !allowed[r] {
				t.Errorf("id %q contains invalid char %q", id, r)
			}
		}
	}
}

func TestGenerate_Uniqueness(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		id, err := Generate()
		if err != nil {
			t.Fatal(err)
		}
		if seen[id] {
			t.Errorf("duplicate id %q", id)
		}
		seen[id] = true
	}
}
