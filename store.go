// Copyright (c) 2026 Operator Pages LLC
// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Store is a local JSON-file-backed store. Mutex-protected.
// Zero external dependencies. Local only. Suitable as sidecar companion.
type Store struct {
	path    string
	mu      sync.Mutex
	entries map[string]*Entry
}

func NewStore(path string) (*Store, error) {
	if path == "" {
		return nil, errors.New("store path required")
	}
	s := &Store{
		path:    path,
		entries: make(map[string]*Entry),
	}
	if err := s.load(); err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("load store: %w", err)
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
		return fmt.Errorf("unmarshal: %w", err)
	}
	for _, e := range list {
		if e.ID == "" {
			continue
		}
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
		return fmt.Errorf("marshal: %w", err)
	}
	// Atomic write: temp file + rename
	dir := filepath.Dir(s.path)
	tmp, err := os.CreateTemp(dir, "kl-store-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp: %w", err)
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // clean up on failure
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return fmt.Errorf("write temp: %w", err)
	}
	if err := tmp.Chmod(0600); err != nil {
		tmp.Close()
		return fmt.Errorf("chmod temp: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp: %w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("rename: %w", err)
	}
	return nil
}

func validateID(id string) error {
	if id == "" {
		return errors.New("id required")
	}
	if len(id) > 256 {
		return errors.New("id too long")
	}
	// Reject path separators and control chars for sidecar safety
	for _, c := range id {
		if c < 32 || c == '/' || c == '\\' || c == ':' {
			return errors.New("id contains invalid characters")
		}
	}
	return nil
}

func validateContent(content string) error {
	if content == "" {
		return errors.New("content required")
	}
	if len(content) > 1<<20 { // 1 MiB
		return errors.New("content too large")
	}
	return nil
}

// Submit creates a new entry as Unverified. Generator cannot set Verified/Disputed.
func (s *Store) Submit(id, content, submittedBy string) (*Entry, error) {
	if err := validateID(id); err != nil {
		return nil, err
	}
	if err := validateContent(content); err != nil {
		return nil, err
	}
	if submittedBy == "" {
		return nil, errors.New("submitted_by required")
	}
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
	if err := validateID(id); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entries[id]
	if !ok {
		return nil, errors.New("not found")
	}
	copied := *e
	return &copied, nil
}

// Challenge moves to Under Review. Authorized person only.
func (s *Store) Challenge(id, by, note string) error {
	if by == "" {
		return errors.New("by required")
	}
	return s.transition(id, StatusUnderReview, by, note, nil)
}

// Verify sets status to Verified or Disputed only if verification block is complete.
func (s *Store) Verify(id string, status string, vb *VerificationBlock, by string) error {
	if by == "" {
		return errors.New("by required")
	}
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
	if by == "" {
		return errors.New("by required")
	}
	return s.transition(id, StatusWithdrawn, by, note, nil)
}

func (s *Store) transition(id, newStatus, by, note string, vb *VerificationBlock) error {
	if err := validateID(id); err != nil {
		return err
	}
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
