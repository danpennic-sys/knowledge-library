package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// Active red-team module for the Knowledge Library store.
// Attempts to violate schema rules, force invalid transitions, inject bad data,
// and probe boundaries. Complements store_test.go.

func TestRedTeamDuplicateID(t *testing.T) {
	s := tempStore(t)
	if _, err := s.Submit("dup", "first", "op"); err != nil {
		t.Fatal(err)
	}
	_, err := s.Submit("dup", "second", "op")
	if err == nil {
		t.Error("red team: duplicate ID was accepted")
	}
}

func TestRedTeamOversizedContent(t *testing.T) {
	s := tempStore(t)
	huge := make([]byte, 1<<20+1) // just over 1 MiB
	for i := range huge {
		huge[i] = 'A'
	}
	_, err := s.Submit("big", string(huge), "op")
	if err == nil {
		t.Error("red team: oversized content was accepted")
	}
}

func TestRedTeamInvalidStatusTransition(t *testing.T) {
	s := tempStore(t)
	if _, err := s.Submit("inv", "item", "op"); err != nil {
		t.Fatal(err)
	}
	// Attempt to force Verified without block via direct status (not possible through API, but probe)
	err := s.transition("inv", StatusVerified, "attacker", "bypass", nil)
	if err == nil {
		t.Error("red team: verified without block was accepted")
	}
}

func TestRedTeamVerificationBypass(t *testing.T) {
	s := tempStore(t)
	if _, err := s.Submit("bypass", "item", "op"); err != nil {
		t.Fatal(err)
	}
	// Nil block
	err := s.Verify("bypass", StatusVerified, nil, "attacker")
	if err == nil {
		t.Error("red team: nil verification block accepted")
	}
	// Empty strings
	empty := &VerificationBlock{What: "", Who: "", Evidence: "", When: time.Now().UTC(), Limits: ""}
	err = s.Verify("bypass", StatusDisputed, empty, "attacker")
	if err == nil {
		t.Error("red team: empty verification block accepted")
	}
}

func TestRedTeamControlCharsInID(t *testing.T) {
	s := tempStore(t)
	_, err := s.Submit("bad\nid", "content", "op")
	if err == nil {
		t.Error("red team: control character in ID accepted")
	}
	_, err = s.Submit("bad\x00id", "content", "op")
	if err == nil {
		t.Error("red team: null byte in ID accepted")
	}
}

func TestRedTeamConcurrentSubmits(t *testing.T) {
	s := tempStore(t)
	var wg sync.WaitGroup
	errors := make(chan error, 10)
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			id := "race-" + string(rune('a'+n))
			_, err := s.Submit(id, "content", "op")
			errors <- err
		}(i)
	}
	wg.Wait()
	close(errors)
	for err := range errors {
		if err != nil {
			t.Errorf("red team concurrent submit error: %v", err)
		}
	}
	// All should exist
	for i := 0; i < 10; i++ {
		id := "race-" + string(rune('a'+i))
		if _, err := s.View(id); err != nil {
			t.Errorf("red team: concurrent submit missing %s", id)
		}
	}
}

func TestRedTeamMalformedJSONRecovery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.json")
	// Write garbage
	if err := os.WriteFile(path, []byte("{not json"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := NewStore(path)
	if err == nil {
		t.Error("red team: malformed JSON was accepted as valid store")
	}
}

func TestRedTeamEmptyFileRecovery(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.json")
	if err := os.WriteFile(path, []byte(""), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := NewStore(path)
	if err != nil {
		t.Fatalf("empty file should be treated as missing or empty: %v", err)
	}
	// Should be usable
	if _, err := s.Submit("after-empty", "content", "op"); err != nil {
		t.Error("red team: could not submit after empty file")
	}
}
