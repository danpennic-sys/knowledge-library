package main

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"
)

// Store is a local JSON-file-backed store. Not concurrent-safe beyond mutex.
// Zero external dependencies. Local only.
type Store struct {
	path    string
	mu      sync.Mutex
	entries map[string]*Entry
}

func NewStore(path string) (*Store, error) {
	s := &Store{
		path:    path,
		entries: make(map[string]*Entry),
	}
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	return s, nil
}

func (s *Store) load() error {
	data, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	var list []*Entry
	if err := json.Unmarshal(data, &list); err != nil {
		return err
	}
	for _, e := range list {
		s.entries[e.ID] = e
	}
	return nil
}

func (s *Store) save() error {
	list := make([]*Entry, 0, len(s.entries))
	for _, e := range s.entries {
		list = append(list, e)
	}
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}

// Submit creates a new entry as Unverified. Generator cannot set Verified/Disputed.
func (s *Store) Submit(id, content, submittedBy string) (*Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.entries[id]; exists {
		return nil, errors.New("id already exists")
	}
	now := time.Now().UTC()
	e := &Entry{
		ID:          id,
		Content:     content,
		Status:      StatusUnverified,
		SubmittedAt: now,
		SubmittedBy: submittedBy,
		History: []HistoryItem{{
			At:     now,
			Status: StatusUnverified,
			Note:   "submitted",
		}},
	}
	s.entries[id] = e
	if err := s.save(); err != nil {
		delete(s.entries, id)
		return nil, err
	}
	return e, nil
}

// View returns a copy of the entry.
func (s *Store) View(id string) (*Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[id]
	if !ok {
		return nil, errors.New("not found")
	}
	// shallow copy sufficient for this MVP
	copied := *e
	return &copied, nil
}

// Challenge moves to Under Review (or records challenge). Authorized person only.
func (s *Store) Challenge(id, by, note string) error {
	return s.transition(id, StatusUnderReview, by, note, nil)
}

// Verify sets status to Verified or Disputed only if verification block is complete.
// Records authorized human decision.
func (s *Store) Verify(id string, status string, vb *VerificationBlock, by string) error {
	if status != StatusVerified && status != StatusDisputed {
		return errors.New("verify only accepts Verified or Disputed")
	}
	if !vb.complete() {
		return errors.New("incomplete verification block")
	}
	return s.transition(id, status, by, "verification recorded", vb)
}

// Withdraw sets status to Withdrawn.
func (s *Store) Withdraw(id, by, note string) error {
	return s.transition(id, StatusWithdrawn, by, note, nil)
}

func (s *Store) transition(id, newStatus, by, note string, vb *VerificationBlock) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[id]
	if !ok {
		return errors.New("not found")
	}
	if !validStatus(newStatus) {
		return errors.New("invalid status")
	}
	if (newStatus == StatusVerified || newStatus == StatusDisputed) && (vb == nil || !vb.complete()) {
		return errors.New("verification block required")
	}
	now := time.Now().UTC()
	e.Status = newStatus
	if vb != nil {
		e.VerificationBlock = vb
	}
	e.History = append(e.History, HistoryItem{
		At:     now,
		Status: newStatus,
		Note:   note + " by " + by,
	})
	return s.save()
}
