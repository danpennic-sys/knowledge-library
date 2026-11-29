package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Specialized test module for the Knowledge Library store.
// Covers KL-MVP-001 Rev 0.1 rules: statuses, verification block requirement,
// append-only history, human decision boundary, validation.
// Intended as a reusable pattern for other modules.

func tempStore(t *testing.T) *Store {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "test-store.json")
	s, err := NewStore(path)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	return s
}

func TestSubmitAndView(t *testing.T) {
	s := tempStore(t)
	e, err := s.Submit("e1", "knowledge item", "operator")
	if err != nil {
		t.Fatal(err)
	}
	if e.Status != StatusUnverified {
		t.Errorf("expected Unverified, got %s", e.Status)
	}
	if e.SubmittedBy != "operator" {
		t.Errorf("submitted_by mismatch")
	}
	if len(e.History) != 1 {
		t.Errorf("expected 1 history item, got %d", len(e.History))
	}

	viewed, err := s.View("e1")
	if err != nil {
		t.Fatal(err)
	}
	if viewed.Content != "knowledge item" || viewed.Status != StatusUnverified {
		t.Errorf("view mismatch")
	}
}

func TestSubmitValidation(t *testing.T) {
	s := tempStore(t)
	_, err := s.Submit("", "content", "by")
	if err == nil {
		t.Error("expected error for empty id")
	}
	_, err = s.Submit("bad/id", "content", "by")
	if err == nil {
		t.Error("expected error for invalid id chars")
	}
	_, err = s.Submit("ok", "", "by")
	if err == nil {
		t.Error("expected error for empty content")
	}
	_, err = s.Submit("ok", "content", "")
	if err == nil {
		t.Error("expected error for empty submitted_by")
	}
}

func TestChallenge(t *testing.T) {
	s := tempStore(t)
	if _, err := s.Submit("e2", "item", "op"); err != nil {
		t.Fatal(err)
	}
	if err := s.Challenge("e2", "reviewer", "needs review"); err != nil {
		t.Fatal(err)
	}
	e, err := s.View("e2")
	if err != nil {
		t.Fatal(err)
	}
	if e.Status != StatusUnderReview {
		t.Errorf("expected Under Review, got %s", e.Status)
	}
	if len(e.History) != 2 {
		t.Errorf("expected 2 history items, got %d", len(e.History))
	}
}

func TestVerifyRequiresCompleteBlock(t *testing.T) {
	s := tempStore(t)
	if _, err := s.Submit("e3", "item", "op"); err != nil {
		t.Fatal(err)
	}
	incomplete := &VerificationBlock{What: "what", Who: "who"} // missing fields
	err := s.Verify("e3", StatusVerified, incomplete, "authority")
	if err == nil {
		t.Error("expected error for incomplete verification block")
	}

	complete := &VerificationBlock{
		What:     "the claim",
		Who:      "authority",
		Evidence: "reviewed source",
		When:     time.Now().UTC(),
		Limits:   "MVP scope",
	}
	if err := s.Verify("e3", StatusVerified, complete, "authority"); err != nil {
		t.Fatal(err)
	}
	e, err := s.View("e3")
	if err != nil {
		t.Fatal(err)
	}
	if e.Status != StatusVerified {
		t.Errorf("expected Verified, got %s", e.Status)
	}
	if e.VerificationBlock == nil || e.VerificationBlock.What != "the claim" {
		t.Error("verification block not recorded")
	}
	if len(e.History) != 2 {
		t.Errorf("expected 2 history items after verify, got %d", len(e.History))
	}
}

func TestVerifyRejectsWrongStatus(t *testing.T) {
	s := tempStore(t)
	if _, err := s.Submit("e4", "item", "op"); err != nil {
		t.Fatal(err)
	}
	vb := &VerificationBlock{
		What: "w", Who: "w", Evidence: "e", When: time.Now().UTC(), Limits: "l",
	}
	err := s.Verify("e4", StatusUnderReview, vb, "authority")
	if err == nil {
		t.Error("expected error for non-Verified/Disputed status")
	}
}

func TestWithdraw(t *testing.T) {
	s := tempStore(t)
	if _, err := s.Submit("e5", "item", "op"); err != nil {
		t.Fatal(err)
	}
	if err := s.Withdraw("e5", "operator", "no longer valid"); err != nil {
		t.Fatal(err)
	}
	e, err := s.View("e5")
	if err != nil {
		t.Fatal(err)
	}
	if e.Status != StatusWithdrawn {
		t.Errorf("expected Withdrawn, got %s", e.Status)
	}
}

func TestHistoryAppendOnly(t *testing.T) {
	s := tempStore(t)
	if _, err := s.Submit("e6", "item", "op"); err != nil {
		t.Fatal(err)
	}
	if err := s.Challenge("e6", "rev", "challenge"); err != nil {
		t.Fatal(err)
	}
	vb := &VerificationBlock{
		What: "w", Who: "w", Evidence: "e", When: time.Now().UTC(), Limits: "l",
	}
	if err := s.Verify("e6", StatusDisputed, vb, "auth"); err != nil {
		t.Fatal(err)
	}
	e, err := s.View("e6")
	if err != nil {
		t.Fatal(err)
	}
	if len(e.History) != 3 {
		t.Fatalf("expected 3 history items, got %d", len(e.History))
	}
	if e.History[0].Status != StatusUnverified ||
		e.History[1].Status != StatusUnderReview ||
		e.History[2].Status != StatusDisputed {
		t.Error("history statuses not in expected order")
	}
}

func TestPersistence(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "persist.json")
	s1, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s1.Submit("persist1", "content", "op"); err != nil {
		t.Fatal(err)
	}

	// New store on same path should load it
	s2, err := NewStore(path)
	if err != nil {
		t.Fatal(err)
	}
	e, err := s2.View("persist1")
	if err != nil {
		t.Fatal(err)
	}
	if e.Status != StatusUnverified {
		t.Error("persisted status mismatch")
	}

	// Cleanup check
	if _, err := os.Stat(path); err != nil {
		t.Error("store file missing after write")
	}
}
